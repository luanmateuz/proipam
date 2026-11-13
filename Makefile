BINARY := proipam
LDFLAGS := -s -w

UI_PATH := web
UI_BUILD := $(UI_PATH)/.output/public
GO_EMBED_DIR := internal/adapter/ui/dist

export CGO_ENABLED := 1

.PHONY: build
build: ui-build go-embed go-build

.PHONY: install
install: go-install ui-install

.PHONY: go-install
go-install:
	@echo ">> installing go dependecies"
	go mod download
	go mod tidy

.PHONY: go-embed
go-embed:
	@test -f $(UI_BUILD)/index.html \
		|| { echo ">> error: $(UI_BUILD)/index.html is missing, run 'make ui-build'"; exit 1;}
	rm -rf $(GO_EMBED_DIR)
	mkdir -p $(GO_EMBED_DIR)
	cp -R $(UI_BUILD)/. $(GO_EMBED_DIR)/
	touch $(GO_EMBED_DIR)/.gitkeep

.PHONY: go-build
go-build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) ./cmd/api

.PHONY: test
test:
	go test -v -cover ./...

.PHONY: run-api
run-api:
	go run cmd/api/main.go

.PHONY: run-web
run-web:
	cd $(UI_PATH) && pnpm run dev

.PHONY: ui-lint
ui-lint:
	cd $(UI_PATH) && pnpm run lint

.PHONY: ui-typecheck
ui-typecheck:
	cd $(UI_PATH) && pnpm run typecheck

.PHONY: ui-install
ui-install:
	@echo ">> installing web(ui) dependecies"
	cd $(UI_PATH) && pnpm install

.PHONY: ui-build
ui-build:
	@test -d $(UI_PATH)/node_modules \
		|| { echo ">> error: $(UI_PATH)/node_modules is missing, run 'make ui-install'."; exit 1;}
	cd $(UI_PATH) && pnpm exec nuxt generate

.PHONY: clean-embed
clean-embed:
	rm -rf $(GO_EMBED_DIR)
	mkdir -p $(GO_EMBED_DIR)
	touch $(GO_EMBED_DIR)/.gitkeep

.PHONY: clean
clean: clean-embed
	rm -f $(BINARY)
	rm -rf $(UI_PATH)/.output $(UI_PATH)/.nuxt
