export GOCACHE ?= $(CURDIR)/.cache/go
.PHONY: check integration build
check:
	test -z "$$(gofmt -l cmd internal desktop.go desktop_test.go)"
	go test ./...
	go vet ./...
	go build ./...
integration:
	test "$$(pkg-config --modversion libjpeg)" = "3.2.1"
	go vet -tags integration ./...
	go test -tags integration -count=1 ./...
build:
	go build -o bin/tools/printcrop ./cmd/printcrop

.PHONY: frontend app
frontend:
	cd frontend && npm run typecheck && npm test && npm run build
app: frontend
	go vet -tags 'desktop production' ./...
	MACOSX_DEPLOYMENT_TARGET=13.0 go test -ldflags="-extldflags=-mmacosx-version-min=13.0" -tags 'desktop production' .
	sh scripts/package.sh

.PHONY: icon
icon:
	mkdir -p .cache/PrintCrop.iconset
	go run scripts/icon.go .cache/PrintCrop.iconset
	iconutil -c icns .cache/PrintCrop.iconset -o scripts/PrintCrop.icns
