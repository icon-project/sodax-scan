# app.css is committed so Docker builds need no Node. After changing templates or css/input.css,
# rebuild it with the Tailwind v3 standalone CLI: https://github.com/tailwindlabs/tailwindcss/releases/tag/v3.4.17
TAILWIND ?= tailwindcss

.PHONY: css build test

css:
	$(TAILWIND) -c tailwind.config.js -i css/input.css -o static/app.css --minify

build:
	go build -o bin/sodax-scan .

test:
	go vet ./... && go test ./...
