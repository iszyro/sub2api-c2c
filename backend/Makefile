.PHONY: build generate test test-unit test-integration test-e2e prepare-go-tmp

VERSION ?= $(shell ./scripts/resolve-version.sh)
LDFLAGS ?= -s -w -X main.Version=$(VERSION)

# Keep local checks within a small machine's memory budget. Production builds
# retain their existing compiler optimizations. Override these variables in CI.
GO_BUILD_ENV ?= GOMAXPROCS=2 GOMEMLIMIT=2GiB
GO_BUILD_FLAGS ?= -p 1
GO_TEST_ENV ?= GOMAXPROCS=2 GOMEMLIMIT=2GiB
GO_TEST_FLAGS ?= -p 1 -gcflags='github.com/Wei-Shaw/sub2api/internal/service/...=-l -c=1'
TEST_PACKAGES ?= ./...

# /tmp may be tmpfs: keep Go work files on the project's disk-backed cache.
GOTMPDIR ?= $(abspath ../.gocache/tmp)
export GOTMPDIR


build: prepare-go-tmp
	$(GO_BUILD_ENV) CGO_ENABLED=0 go build $(GO_BUILD_FLAGS) -ldflags="$(LDFLAGS)" -trimpath -o bin/server ./cmd/server

generate: prepare-go-tmp
	$(GO_BUILD_ENV) go generate ./ent
	$(GO_BUILD_ENV) go generate ./cmd/server

test: prepare-go-tmp
	$(GO_TEST_ENV) go test $(GO_TEST_FLAGS) $(TEST_PACKAGES)
	$(GO_TEST_ENV) golangci-lint run ./...

test-unit: prepare-go-tmp
	$(GO_TEST_ENV) go test $(GO_TEST_FLAGS) -tags=unit $(TEST_PACKAGES)

test-integration: prepare-go-tmp
	$(GO_TEST_ENV) go test $(GO_TEST_FLAGS) -tags=integration $(TEST_PACKAGES)

test-e2e: prepare-go-tmp
	./scripts/e2e-test.sh

test-e2e-local: prepare-go-tmp
	$(GO_TEST_ENV) go test $(GO_TEST_FLAGS) -tags=e2e -v -timeout=300s ./internal/integration/...

prepare-go-tmp:
	@mkdir -p "$(GOTMPDIR)"
