# Go project targets used by agents and CI.
# AREA scopes tests: a package path for test-area (internal/billing),
# an E2E test name segment for e2e (Billing -> TestE2EBilling*).

GO ?= go
AREA ?=

.PHONY: build test test-area e2e e2e-update fmt fmt-check vet staticcheck lint vuln cover check tools

build:
	$(GO) build ./...

test:
	$(GO) test -race ./...

test-area:
	@test -n "$(AREA)" || { echo "usage: make test-area AREA=internal/billing"; exit 1; }
	$(GO) test -race ./$(AREA)/...

e2e:
	$(GO) test -tags e2e -race -run 'TestE2E$(AREA)' ./...

e2e-update:
	UPDATE_GOLDEN=1 $(GO) test -tags e2e -count=1 -run 'TestE2E$(AREA)' ./...

fmt:
	gofmt -w .

fmt-check:
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

vet:
	$(GO) vet ./...
	$(GO) vet -tags e2e ./...

staticcheck:
	$(GO) tool staticcheck ./...

lint: vet staticcheck

vuln:
	$(GO) tool govulncheck ./...

cover:
	$(GO) test -race -coverprofile=coverage.out ./...
	$(GO) tool cover -func=coverage.out | tail -1

check: fmt-check vet staticcheck vuln test

# One-time setup per project: pins the linters in go.mod as tool dependencies.
tools:
	$(GO) get -tool honnef.co/go/tools/cmd/staticcheck@latest
	$(GO) get -tool golang.org/x/vuln/cmd/govulncheck@latest
