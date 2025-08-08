build: build-reader build-go-writer

build-reader:
    go build -o go/bin/csqlc-go-reader go/cmd/reader

build-go-writer:
    go build -o go/bin/csqlc-go-writer go/cmd/go_writer

proto:
    protoc --go_out=go --go_opt=paths=source_relative \
           ./proto/csqlc.proto

default: build
