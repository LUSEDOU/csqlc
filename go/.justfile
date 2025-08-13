gen: build-reader build-go-writer

build-reader:
    go build -o ./bin/csqlc-go-reader ./cmd/csqlc-go-reader

build-go-writer:
    go build -o ./bin/csqlc-go-writer ./cmd/csqlc-go-writer

gen_test: gen
    echo "Generating Go code from SQL files in ./testdata"
    for file in ./testdata/*/*.sql; do \
        if [ -f "$file" ]; then \
            echo "Processing $file"; \
            dir=$(dirname "$file"); \
            base=$(basename "$file" .sql); \
            if [ -f "$dir/$base.go" ]; then \
                mv "$dir/$base.go" "$dir/$base.go.bak"; \
            fi; \
            cat "$file" | ./bin/csqlc-go-reader | ./bin/csqlc-go-writer > "$dir/$base.go"; \
        fi; \
    done

default: gen
