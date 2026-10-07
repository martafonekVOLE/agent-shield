.PHONY: build install test vet fmt

build:
	go build -o cmd/agent-shield/agent-shield ./cmd/agent-shield

install:
	go install ./cmd/agent-shield
	ln -sf $$(go env GOPATH)/bin/agent-shield $$(go env GOPATH)/bin/shield

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -l .
