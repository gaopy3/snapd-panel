.PHONY: build test check package
build:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -buildvcs=false -trimpath -ldflags="-s -w" -o dist/snapd-panel ./cmd/snapd-panel

test:
	go test ./...
	go vet ./...

check: test
	bash -n scripts/install.sh
	for f in web/*.js; do node --check "$$f" || exit 1; done
	node --test tests/*.test.cjs

package: build
	COPYFILE_DISABLE=1 tar --format=ustar -czf dist/snapd-panel-linux-arm64.tar.gz dist/snapd-panel scripts/install.sh deploy/systemd README.md docs/operations.md SECURITY.md
