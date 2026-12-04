.PHONY: build test clean

build:
	go build -o scrip2go ./cmd/scrip2go
	go build -o script-auditor ./cmd/script-auditor

test:
	go vet ./...
	go test ./...

clean:
	rm -f scrip2go script-auditor
