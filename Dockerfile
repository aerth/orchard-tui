FROM debian:trixie-slim
RUN apt update && apt upgrade -y && apt install -y bash bat gum curl wget
RUN cd /bin/ && ln -s batcat bat || true
RUN useradd username
RUN mkdir -p /home/username && chown 1000:1000 /home/username
RUN mkdir /src && chown 1000:1000 /src
USER 1000:1000
COPY ./tmp/otools /home/username/src/otools
RUN mv -t /home/username/src/otools/disabled /home/username/src/otools/toolboxes/web
COPY ./bin/orchard-tui /bin/
WORKDIR /src
ENTRYPOINT ["/bin/orchard-tui"]
