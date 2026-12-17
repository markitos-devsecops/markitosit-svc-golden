cd internal/infrastructure/proto && \
PATH="$HOME/.local/bin:$PATH" protoc \
    --go_out=../gapi --go_opt=paths=source_relative \
    --go-grpc_out=../gapi --go-grpc_opt=paths=source_relative \
    model.proto
