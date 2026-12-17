package gapi

import (
	"context"
	"degops-svc-golden/internal/application"
	"degops-svc-golden/internal/domain/models"
	"degops-svc-golden/internal/domain/persistence"
	"degops-svc-golden/internal/domain/types"
	"degops-svc-golden/internal/infrastructure/clients"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var _ ChangeServiceServer = (*Server)(nil)

var (
	ErrRequestRequired = status.Error(codes.InvalidArgument, "request is required")
)

type Server struct {
	UnimplementedChangeServiceServer

	repository        persistence.Repository
	createUseCase     *application.CreateUseCase
	updateUseCase     *application.UpdateUseCase
	getUseCase        *application.GetUseCase
	deleteUseCase     *application.DeleteUseCase
	listByUserUseCase *application.ListByUserUseCase
}

func NewServer(repository persistence.Repository) *Server {
	return &Server{
		repository:        repository,
		createUseCase:     application.NewCreateUseCase(repository),
		updateUseCase:     application.NewUpdateUseCase(repository),
		getUseCase:        application.NewGetUseCase(repository),
		deleteUseCase:     application.NewDeleteUseCase(repository),
		listByUserUseCase: application.NewListByUserUseCase(repository),
	}
}

func (s *Server) Healthy(ctx context.Context, _ *emptypb.Empty) (*HealthyResponse, error) {
	if err := s.repository.Ping(ctx); err != nil {
		return nil, status.Error(codes.Internal, "database ping failed")
	}

	metrics, err := structpb.NewStruct(map[string]any{
		"database": "ok",
	})
	if err != nil {
		return nil, status.Error(codes.Internal, "create health metrics")
	}

	return &HealthyResponse{Metrics: metrics}, nil
}

func (s *Server) Create(_ context.Context, request *CreateChangeRequest) (*CreateChangeResponse, error) {
	if request == nil {
		return nil, ErrRequestRequired
	}

	id, err := s.createUseCase.Execute(
		request.UserId,
		request.Name,
		request.Description,
		request.Tags,
	)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &CreateChangeResponse{Id: *id}, nil
}

func (s *Server) Update(_ context.Context, request *UpdateChangeRequest) (*emptypb.Empty, error) {
	if request == nil {
		return nil, ErrRequestRequired
	}

	if err := s.updateUseCase.Execute(
		request.Id,
		request.Name,
		request.Description,
		request.Tags,
	); err != nil {
		return nil, toGRPCError(err)
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) Get(_ context.Context, request *GetChangeRequest) (*Change, error) {
	if request == nil {
		return nil, ErrRequestRequired
	}

	model, err := s.getUseCase.Execute(request.Id)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return changeToProto(model), nil
}

func (s *Server) Delete(_ context.Context, request *DeleteChangeRequest) (*emptypb.Empty, error) {
	if request == nil {
		return nil, ErrRequestRequired
	}

	if err := s.deleteUseCase.Execute(request.Id); err != nil {
		return nil, toGRPCError(err)
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) ListByUser(_ context.Context, request *ListChangesByUserRequest) (*ListChangesByUserResponse, error) {
	if request == nil {
		return nil, ErrRequestRequired
	}

	models, err := s.listByUserUseCase.Execute(request.UserId)
	if err != nil {
		return nil, toGRPCError(err)
	}

	changes := make([]*Change, 0, len(models))
	for _, model := range models {
		changes = append(changes, changeToProto(model))
	}

	return &ListChangesByUserResponse{Changes: changes}, nil
}

func changeToProto(model *models.Change) *Change {
	return &Change{
		Id:          model.Id.Value(),
		UserId:      model.UserId.Value(),
		Name:        model.Name.Value(),
		Description: model.Description.Value(),
		Tags:        model.Tags.String(),
		CreatedAt:   timestamppb.New(model.CreatedAt),
		UpdatedAt:   timestamppb.New(model.UpdatedAt),
	}
}

func toGRPCError(err error) error {
	switch {
	case errors.Is(err, types.ErrInvalidId),
		errors.Is(err, types.ErrInvalidSlug),
		errors.Is(err, types.ErrInvalidDescription),
		errors.Is(err, types.ErrInvalidTags),
		errors.Is(err, types.ErrTooManyTags):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, clients.ErrRecordNotFound):
		return status.Error(codes.NotFound, "change not found")
	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
