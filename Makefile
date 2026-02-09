.PHONY: all dev prod test clean

# 2. The 'all' target is required by many linters. 
all: dev

# Run with Hot Reload and Debug logs
dev:
	MODE=DEBUG air

# Build and run the final binary
prod:
	go build -o ./bin/server ./cmd/server.go
	MODE=INFO ./bin/server

# Standard target to run your Go tests
test:
	go test ./...

# Standard target to delete temporary build files
clean:
	rm -rf ./tmp
	rm -rf ./bin
