export GOCACHE ?= $(CURDIR)/.cache/go
JPEG_TOOLS := $(CURDIR)/.cache/jpeg-toolchain

.PHONY: check integration build jpeg-tools
check:
	test -z "$$(gofmt -l cmd internal *.go)"
	go test ./...
	go vet ./...
	go build ./...
jpeg-tools:
	python3 scripts/jpeg-toolchain.py
integration: jpeg-tools
	go vet -tags integration ./...
	PATH="$(JPEG_TOOLS)/bin:$$PATH" PRINTCROP_JPEG="$(JPEG_TOOLS)" go test -tags integration -count=1 ./...
build:
	go build -o bin/tools/printcrop ./cmd/printcrop

.PHONY: frontend app
frontend:
	cd frontend && npm run typecheck && npm test && npm run build
app: frontend
	sh scripts/package.sh

.PHONY: icon
icon:
	mkdir -p .cache/PrintCrop.iconset
	go run scripts/icon.go .cache/PrintCrop.iconset
	iconutil -c icns .cache/PrintCrop.iconset -o scripts/PrintCrop.icns
