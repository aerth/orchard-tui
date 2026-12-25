GIT_TAG := $(shell git describe --tags --always --dirty)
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
	bash ./contrib/regenerate_docs.bash flags
genhelpslash:
	bash ./contrib/regenerate_docs.bash slash
genhelpkeybinds:
	bash ./contrib/regenerate_docs.bash keybinds
fixupdocs:
	orchard-io --with-bash <contrib/fixup_docs.md
genhelp: gen genhelpslash genhelpflags genhelpkeybinds fixupdocs

docker:
	bash ./contrib/build_docker.bash
lint:
	@! golangci-lint run  | grep -v '^0 issues.$$'
lintfix:
	@! golangci-lint run --fix | grep -v '^0 issues.$$'
autolint: lintfix goimports
goimports:
	@! goimports -w 

dev:
	@test ! -e go.dev.work || GOWORK=$${PWD}/go.dev.work ${MAKE} build install
	@test -e go.dev.work || go ${MAKE} build install

