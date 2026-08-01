.PHONY: format format-check vet test race coverage build unsafe-check verify clean

GO ?= go
BINARY ?= bin/tinycolor

format:
	gofmt -w $$(find . -name '*.go' -not -path './.git/*')

format-check:
	@test -z "$$(gofmt -l $$(find . -name '*.go' -not -path './.git/*'))"

vet:
	$(GO) vet ./...

test:
	$(GO) test ./...

race:
	$(GO) test -race ./...

coverage:
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -func=coverage.out

build:
	$(GO) build -trimpath -o $(BINARY) ./cmd/tinycolor

unsafe-check:
	$(GO) test ./tests/port

verify: format-check vet test build unsafe-check

clean:
	$(GO) clean -testcache
	rm -f $(BINARY) $(BINARY).exe coverage.out
