BINARY := my-cli-tool

.PHONY: build run test clean dist

build:
	go build -o bin/$(BINARY) .

run:
	go run . $(ARGS)

test:
	go test ./...

clean:
	rm -rf bin dist

dist:
	GOOS=linux GOARCH=amd64 go build -o dist/$(BINARY)-linux-amd64 .
	GOOS=darwin GOARCH=arm64 go build -o dist/$(BINARY)-darwin-arm64 .
	GOOS=windows GOARCH=amd64 go build -o dist/$(BINARY)-windows-amd64.exe .
