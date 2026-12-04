.PHONY: build test clean

build:
	go build -o scrip2go ./cmd/scrip2go

test:
	go vet ./...
	go test ./...

clean:
	rm -f scrip2go
