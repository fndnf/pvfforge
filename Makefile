.PHONY: kb icon build build-darwin build-windows build-windows-arm64 release test test-race vet clean

CGO_ENABLED := 0
export CGO_ENABLED

VERSION ?= $(shell git describe --tags --exact-match 2>/dev/null || echo 0.1.0-dev)
LDFLAGS := -s -w -X pvfforge/internal/app.Version=$(VERSION)

kb:
	go generate ./internal/kb

icon:
	go run scripts/genicon.go

build: build-darwin

build-darwin: kb
	@mkdir -p bin
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/pvfforge ./cmd/pvfforge

build-windows: kb
	@mkdir -p dist/windows-amd64
	GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS) -H=windowsgui" -o dist/windows-amd64/PvfForge.exe ./cmd/pvfforge

build-windows-arm64: kb
	@mkdir -p dist/windows-arm64
	GOOS=windows GOARCH=arm64 go build -trimpath -ldflags "$(LDFLAGS) -H=windowsgui" -o dist/windows-arm64/PvfForge.exe ./cmd/pvfforge

release:
	@bash scripts/package-release.sh "$(VERSION)"

test: kb
	go test -count=1 ./...

test-race: kb
	CGO_ENABLED=1 go test -race ./...

vet:
	go vet ./...
	GOOS=windows GOARCH=amd64 go vet ./...
	GOOS=windows GOARCH=arm64 go vet ./...

clean:
	rm -rf bin dist internal/kb/embedded/*.gz
