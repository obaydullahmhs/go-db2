.PHONY: test build clean install lint

# Build the project
build:
	go build -v ./...

# Run tests
test:
	go test -v -race -coverprofile=coverage.txt -covermode=atomic ./...

# Run tests with coverage report
coverage: test
	go tool cover -html=coverage.txt

# Install dependencies
deps:
	go mod download
	go mod tidy

# Run linter
lint:
	golangci-lint run ./...

# Format code
fmt:
	go fmt ./...
	gofmt -s -w .

# Run examples
example-basic:
	cd examples/basic && go run main.go

example-advanced:
	cd examples/advanced && go run main.go

# Clean build artifacts
clean:
	go clean
	rm -f coverage.txt

# Run all checks
check: fmt lint test

# Install the driver
install:
	go install

# Generate documentation
docs:
	godoc -http=:6060

.DEFAULT_GOAL := build
