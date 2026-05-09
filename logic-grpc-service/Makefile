.PHONY: run build proto tidy

# Start the logic gRPC service (requires config/config.yaml)
run:
	go run main.go

# Build binary
build:
	go build -o bin/logic-grpc-service main.go

# Install dependencies
tidy:
	go mod tidy

# Regenerate proto (requires protoc + protoc-gen-go + protoc-gen-go-grpc)
proto:
	protoc \
		--go_out=pb --go_opt=paths=source_relative \
		--go-grpc_out=pb --go-grpc_opt=paths=source_relative \
		-I ../proto ../proto/recruitment.proto
