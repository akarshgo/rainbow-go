build:
	@go build -o bin/rainbow

run: build
	@./bin/rainbow