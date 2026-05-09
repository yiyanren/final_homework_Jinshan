.PHONY: run build tidy

# Start the Gin HTTP gateway (requires config/config.yaml)
run:
	go run main.go

# Build binary
build:
	go build -o bin/web-gin-service main.go

# Install dependencies
tidy:
	go mod tidy
