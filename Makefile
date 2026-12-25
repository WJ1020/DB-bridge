SHELL := /bin/bash
GO := go
NPM := npm
.PHONY: all ui check race macos windows linux smoke qwen-test

all: check

ui:
	cd frontend && $(NPM) ci && $(NPM) run build

check: ui
	node --test frontend/tests/*.test.js
	$(GO) mod verify
	test -z "$$(gofmt -l *.go internal)"
	$(GO) vet ./...
	$(GO) test -count=1 ./...

race: ui
	$(GO) test -race -count=1 ./...

macos: ui
	bash build/macos/package.sh
	bash build/macos/dmg.sh

windows: ui
	bash build/windows/package.sh

linux: ui
	sh build/linux/package.sh

smoke:
	python3 scripts/smoke.py "$(BIN)"

# Run the installed Qwen Code CLI against the packaged server in an empty home.
qwen-test:
	test -n "$(BIN)" && test -f "$(BIN)"
	DBBRIDGE_TEST_QWEN_BINARY="$(BIN)" $(GO) test -count=1 -run '^TestIsolatedQwen$$' -v .
