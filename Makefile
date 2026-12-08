# Rezervasyon — geliştirme komutları
BIN      := bin/app
VERSION  := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS  := -s -w -X reservation/internal/httpapi.Version=$(VERSION)

.PHONY: dev api web-dev web build release test vet fmt clean dist-placeholder sqlc e2e

## dev: Go API (:8080) + Vite (:5173, /api proxy) birlikte; tarayıcıda http://localhost:5173
dev: dist-placeholder web/node_modules
	@trap 'kill 0' INT TERM EXIT; \
	go run ./cmd/app serve & \
	npm --prefix web run dev -- --host & \
	wait

api: dist-placeholder
	go run ./cmd/app serve

web-dev: web/node_modules
	npm --prefix web run dev -- --host

web/node_modules: web/package.json
	npm --prefix web install
	@touch web/node_modules

## web: arayüzü web/dist'e derle
web: web/node_modules
	npm --prefix web run build

## build: arayüz + tek binary (bin/app)
build: web
	CGO_ENABLED=0 go build -trimpath -ldflags '$(LDFLAGS)' -o $(BIN) ./cmd/app

## release: Linux sunucu için binary (ARCH=amd64|arm64)
ARCH ?= amd64
release: web
	CGO_ENABLED=0 GOOS=linux GOARCH=$(ARCH) go build -trimpath -ldflags '$(LDFLAGS)' -o bin/app-linux-$(ARCH) ./cmd/app

test: dist-placeholder
	go test ./...

## e2e: mobil duman testi (yüklü Google Chrome ile, derlenmiş binary üzerinde)
e2e: build
	npm --prefix web run e2e

vet: dist-placeholder
	go vet ./...

## sqlc: internal/db/queries/*.sql → internal/db/store (CGO gerekir; ilk çalıştırma ~1 dk derler)
SQLC_VERSION := v1.31.1
sqlc:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION) generate

fmt:
	gofmt -w cmd internal web/embed.go

clean:
	rm -rf ./bin ./web/dist

# go:embed needs web/dist to exist; before the first `make web` it is just an empty placeholder.
dist-placeholder:
	@mkdir -p web/dist && [ -n "$$(ls -A web/dist)" ] || touch web/dist/.placeholder
