FROM debian:trixie-slim AS builder
RUN apt-get update && apt-get upgrade -y && apt-get install -y \
    build-essential git golang-go libsqlite3-dev
WORKDIR /src/orchard-tui
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download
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
RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        bash \
        binutils \
        build-essential \
        curl \
        wget \
        sqlite3 \
        file \
        uuid-runtime \
        man-db \
        python3 \
        libsqlite3-dev \
        bat \
        gum \
        procps \
        git \
        jq \
        yq \
        less \
        tmux \
        net-tools \
        rsync \
        gawk \
        bsdgames \
        iproute2 \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/* \
    && ln -s /usr/bin/batcat /usr/local/bin/bat
RUN groupadd --gid 1000 username \
    && useradd --create-home --uid 1000 --gid 1000 username \
    && mkdir -p /src \
    && chown -R 1000:1000 /src /home/username
RUN mkdir -p /home/username/.local/state/orchard && chown -R 1000:1000 /home/username
COPY --chown=1000:1000 ./tmp/otools /home/username/src/otools
# cache above
COPY --from=builder /src/orchard-tui/bin/orchard-tui /bin/
USER 1000:1000
ENV HOME=/home/username
ENV ORCHARD_TOOLS=/home/username/src/otools
ENV ORCHARD_DB=/home/username/.local/state/orchard/orchard.db
VOLUME /home/username/.local/state/orchard
VOLUME /home/username/src/otools
WORKDIR /src
ENTRYPOINT ["/bin/orchard-tui"]
