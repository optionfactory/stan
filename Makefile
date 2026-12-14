REPO_OWNER = optionfactory
REPO_NAME = stan
VERSION = 1.0.0
GOVULNCHECK_VERSION = 1.11.0
# linux-packages packages only release assets named <name>-linux-amd64-musl: the binary is static, with no libc at all
ASSET = $(REPO_NAME)-linux-amd64-musl

.ONESHELL:
.SHELLFLAGS = -ec
.PHONY: build test clean check-updates pushed publish-github

build:
	mkdir -p bin
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w -X main.version=$(VERSION)" -o bin/$(ASSET) .

test:
	go test ./...

clean:
	rm -rf bin

check-updates:
	@check() {
	  [ "$$2" = "$$3" ] && symbol="\033[1;32m✓\033[0m" || symbol="\033[1;31m✗\033[0m"
	  printf "%b %-45s: current: %-12s latest: %s\n" "$$symbol" "$$1" "$$2" "$$3"
	}
	check go "$$(go list -m -f '{{.GoVersion}}')" "$$(curl -s 'https://go.dev/dl/?mode=json' | jq -r '.[0].version | ltrimstr("go")')"
	check govulncheck "$(GOVULNCHECK_VERSION)" "$$(go list -m golang.org/x/vuln@latest | cut -d' ' -f2 | cut -c2-)"
	go list -m -u -f '{{if and (not .Indirect) (not .Main)}}{{.Path}} {{.Version}} {{if .Update}}{{.Update.Version}}{{else}}{{.Version}}{{end}}{{end}}' all |
	  while read -r module current latest; do check "$$module" "$$current" "$$latest"; done
	echo
	go run golang.org/x/vuln/cmd/govulncheck@v$(GOVULNCHECK_VERSION) ./...

# the release is tagged on the commit GitHub has: only a clean tree, with master pushed
pushed:
	git diff --quiet HEAD || { echo "uncommitted changes: commit them first"; exit 1; }
	git fetch -q origin master
	[ "$$(git rev-parse HEAD)" = "$$(git rev-parse origin/master)" ] || { echo "master is not pushed: push it first"; exit 1; }

# the release linux-packages builds the stan package from: the binary and its checksum
publish-github: pushed build
	(cd bin && sha256sum $(ASSET) > SHA256SUMS)
	gh release create "v$(VERSION)" bin/$(ASSET) bin/SHA256SUMS \
	  --repo "$(REPO_OWNER)/$(REPO_NAME)" \
	  --title "v$(VERSION)" \
	  --target master \
	  --notes ""
