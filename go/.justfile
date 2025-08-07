build: build-reader build-go-writer

build-reader:
    go build -o ./bin/csqlc-go-reader ./cmd/reader

build-go-writer:
    go build -o ./bin/csqlc-go-writer ./cmd/go_writer

default: build
