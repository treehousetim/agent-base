.PHONY: build test e2e e2e-update fmt fmt-check vet lint vuln check

build:
	go build -o bin/base ./cmd/base

test:
	go test -race ./...

# End-to-end tests compare against the golden files in testdata/e2e.
e2e:
	go test -race -tags e2e -run TestE2E ./...

# Rewrite the golden files, then review the diff before committing.
e2e-update:
	go test -tags e2e -run TestE2E ./internal/cli -update

fmt:
	gofmt -w .

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "not formatted:"; gofmt -l .; exit 1)

vet:
	go vet ./...
	go vet -tags e2e ./...

lint:
	go tool staticcheck ./...

vuln:
	go tool govulncheck ./...

check: fmt-check vet lint vuln test e2e
