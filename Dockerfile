FROM debian:trixie-slim AS builder
RUN apt update && apt upgrade -y && apt install -y build-essential git golang-go jq make sqlite3 libsqlite3-dev
WORKDIR /src/orchard-tui
COPY go.mod go.sum .
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . /src/orchard-tui
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
	make buildapp

FROM debian:trixie-slim AS orchard
LABEL org.opencontainers.image.source="https://github.com/aerth/orchard-tui"
LABEL org.opencontainers.image.authors="aerth@localhost"
LABEL org.opencontainers.image.description="orchard-tui is a terminal UI for orchard."
LABEL org.opencontainers.image.title="orchard-tui"
LABEL org.opencontainers.image.url="https://github.com/aerth/orchard-tui"
RUN apt update && apt upgrade -y && apt install -y bash bat gum curl wget jq html2text sqlite3
RUN cd /bin/ && ln -s batcat bat || true
RUN useradd username
RUN mkdir -p /home/username/.local/state/orchard && chown -R 1000:1000 /home/username
RUN mkdir /src && chown 1000:1000 /src
COPY ./tmp/otools /home/username/src/otools
RUN chown -R 1000:1000 /home/username
# cache above
COPY --from=builder /src/orchard-tui/bin/orchard-tui /bin/
USER 1000:1000
ENV HOME=/home/username
VOLUME ["/src"]
WORKDIR /src
ENTRYPOINT ["/bin/orchard-tui"]
