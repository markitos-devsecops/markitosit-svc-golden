package gapi_test

import (
	"context"
	"degops-svc-golden/internal/infrastructure/clients"
	"degops-svc-golden/internal/infrastructure/gapi"
	testrepository "degops-svc-golden/internal/test"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

const testPostgresDSN = "postgres://postgres:postgres@localhost:5432/service_changes?sslmode=disable"

func TestHealthy(t *testing.T) {
	repository := testrepository.NewRepositoryStubSpy()
	server := gapi.NewServer(repository)

	response, err := server.Healthy(t.Context(), &emptypb.Empty{})

	require.NoError(t, err)
	assert.True(t, repository.PingCalled)
	assert.Equal(t, "ok", response.Metrics.AsMap()["database"])
}

func TestChangeServiceEndToEnd(t *testing.T) {
	repository, err := clients.NewPostgresRepository(testPostgresDSN)
	require.NoError(t, err)

	client := startTestServer(t, gapi.NewServer(repository))

	createResponse, err := client.Create(t.Context(), &gapi.CreateChangeRequest{
		UserId:      "920e00e0-e677-43ba-aada-c1f657f1350d",
		Name:        "test-slug",
		Description: "test-description",
		Tags:        "tag1,tag2",
	})
	require.NoError(t, err)
	require.NotEmpty(t, createResponse.Id)

	t.Cleanup(func() {
		_, _ = client.Delete(context.Background(), &gapi.DeleteChangeRequest{Id: createResponse.Id})
	})

	change, err := client.Get(t.Context(), &gapi.GetChangeRequest{Id: createResponse.Id})
	require.NoError(t, err)
	assert.Equal(t, createResponse.Id, change.Id)

	_, err = client.Update(t.Context(), &gapi.UpdateChangeRequest{
		Id:          createResponse.Id,
		Name:        "updated-slug",
		Description: "updated-description",
		Tags:        "updated,tag",
	})
	require.NoError(t, err)

	change, err = client.Get(t.Context(), &gapi.GetChangeRequest{Id: createResponse.Id})
	require.NoError(t, err)
	assert.Equal(t, "updated-slug", change.Name)
	assert.Equal(t, "updated-description", change.Description)
	assert.Equal(t, "updated,tag", change.Tags)

	listResponse, err := client.ListByUser(t.Context(), &gapi.ListChangesByUserRequest{
		UserId: "920e00e0-e677-43ba-aada-c1f657f1350d",
	})
	require.NoError(t, err)
	found := false
	for _, listedChange := range listResponse.Changes {
		if listedChange.Id == change.Id {
			found = true
			assert.Equal(t, change.Name, listedChange.Name)
			assert.Equal(t, change.Description, listedChange.Description)
			assert.Equal(t, change.Tags, listedChange.Tags)
			break
		}
	}
	assert.True(t, found)

	_, err = client.Delete(t.Context(), &gapi.DeleteChangeRequest{Id: createResponse.Id})
	require.NoError(t, err)

	_, err = client.Get(t.Context(), &gapi.GetChangeRequest{Id: createResponse.Id})
	assert.Equal(t, codes.NotFound, status.Code(err))
}

func startTestServer(t *testing.T, service gapi.ChangeServiceServer) gapi.ChangeServiceClient {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	server := grpc.NewServer()
	gapi.RegisterChangeServiceServer(server, service)

	go func() {
		_ = server.Serve(listener)
	}()

	t.Cleanup(func() {
		server.Stop()
		_ = listener.Close()
	})

	connection, err := grpc.NewClient(
		listener.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = connection.Close()
	})

	return gapi.NewChangeServiceClient(connection)
}
