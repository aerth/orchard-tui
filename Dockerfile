FROM debian:trixie-slim
RUN apt update && apt upgrade -y && apt install -y bash bat gum curl wget
RUN cd /bin/ && ln -s batcat bat || true
RUN useradd username
RUN mkdir -p /home/username && chown 1000:1000 /home/username
RUN mkdir /src && chown 1000:1000 /src
COPY ./tmp/otools /home/username/src/otools
RUN mv -t /home/username/src/otools/disabled /home/username/src/otools/toolboxes/web
RUN chown -R 1000:1000 /home/username
# cache above
COPY ./bin/orchard-tui /bin/
USER 1000:1000
WORKDIR /src
ENTRYPOINT ["/bin/orchard-tui"]
