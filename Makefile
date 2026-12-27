.PHONY: build web binaries demo test smoke

build: web binaries

web:
	npm --prefix web ci
	npm --prefix web run build

binaries:
	go build -o bin/ghost-server ./cmd/server
	go build -o bin/ghost ./cmd/ghost

demo: build
	GHOST_DEMO=1 ./bin/ghost-server

test:
	go test -race ./...
	go vet ./...

smoke: binaries
	./scripts/smoke.sh

.PHONY: dev
dev: build
	@set -a; . ./.env.dev && set +a && exec ./bin/ghost-server
