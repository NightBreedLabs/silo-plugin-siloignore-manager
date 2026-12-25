BINARY := siloignore-manager
PLATFORMS := linux/amd64 linux/arm64

.PHONY: build build-all test clean

build:
	go build -o dist/$(BINARY) .

build-all:
	@mkdir -p dist
	@for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; \
		echo "Building plugin-$$os-$$arch"; \
		GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 go build -buildvcs=false -trimpath -o dist/plugin-$$os-$$arch .; \
	done
	@cd dist && sha256sum plugin-* > checksums.txt

test:
	go test -v ./...

clean:
	rm -rf dist
