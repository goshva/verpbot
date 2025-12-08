.PHONY: build run clean deps

build:
	@echo "🚀 Building bot..."
	go build -o bin/bot ./cmd/bot

run:
	@echo "🤖 Running bot..."
	go run ./cmd/bot

deps:
	@echo "📦 Installing dependencies..."
	go mod tidy

clean:
	@echo "🧹 Cleaning..."
	rm -rf bin/
	go clean -modcache

test:
	@echo "🧪 Testing..."
	go test ./...

all: deps build