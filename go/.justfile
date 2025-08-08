gen: build-reader build-go-writer

build-reader:
    go build -o ./bin/csqlc-go-reader ./cmd/csqlc-go-reader

build-go-writer:
    go build -o ./bin/csqlc-go-writer ./cmd/csqlc-go-writer

default: gen
