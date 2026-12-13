GIT_TAG := $(shell git tag | sort -V | tail -n 1)
GIT_COMMIT := $(shell git rev-parse HEAD)
XLDFLAGS=-w -s -X main.version=${GIT_TAG} -X main.gitcommit=${GIT_COMMIT} -X 'main.buildtime=$$(date)'
XGOFLAGS=-v -trimpath -tags "netgo osusergo"
build: buildapp buildtests
buildapp:
	@echo GOWORK=${GOWORK}
	go build ${XGOFLAGS} -ldflags="${XLDFLAGS}" -v -o bin/ ./...
buildtests:
	@echo GOWORK=${GOWORK}
	go test -c ${XGOFLAGS} -ldflags="${XLDFLAGS}" -o bin/ ./...
	# compiled successfully! start with:
	# bin/orchard-tui -db history.db 2>./orchard.log
	ls -l bin/*
clean:
	rm -rf bin
run: build
	bin/orchard-tui --version
demo: build
	bin/orchard-tui --thread welcome
gen: build
	bin/orchard-tui -h |& tail -n +2 >flags.txt
install:
	install bin/orchard-tui ~/bin/
genhelpflags:
	rm -f docs/helpflags.md
	ORCHARD_TOOLS=../otools orchard-io <<<"for our TUI, use create_file to update docs/helpflags.md based on ./flags.txt file. use nice markdown."
genhelpslash:
	rm -f docs/helpslash.md
	ORCHARD_TOOLS=../otools orchard-io <<<"for our TUI, use create_file to update docs/helpslash.md based on ./slashcommands.go file. use nice markdown."
genhelpkeybinds:
	rm -f docs/helpkeybinds.md
	ORCHARD_TOOLS=../otools orchard-io <<<"for our TUI, use create_file to update docs/helpkeybinds.md based on ./tuiloop.go file. use nice markdown."
genhelp: gen genhelpflags genhelpslash genhelpkeybinds

docker:
	bash ./contrib/build_docker.bash
lint:
	@! golangci-lint run  | grep -v '^0 issues.$$'
lintfix:
	@! golangci-lint run --fix | grep -v '^0 issues.$$'

dev:
	GOWORK=$${PWD}/go.dev.work ${MAKE} build install
