FROM golang:1.27-trixie AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/audio-gateway .
# Collect notices for the Go toolchain and the modules linked into the binary.
RUN set -eu; \
    licenses=/out/licenses; \
    install -Dm644 LICENSE "$licenses/audio-gateway/LICENSE"; \
    goroot="$(go env GOROOT)"; \
    install -Dm644 "$goroot/LICENSE" "$licenses/go/LICENSE"; \
    install -Dm644 "$goroot/PATENTS" "$licenses/go/PATENTS"; \
    CGO_ENABLED=0 go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' . > /tmp/audio-gateway-modules; \
    sort -u -o /tmp/audio-gateway-modules /tmp/audio-gateway-modules; \
    while read -r module directory; do \
        [ -n "$module" ] || continue; \
        for notice in "$directory"/LICENSE* "$directory"/NOTICE* "$directory"/COPYING* "$directory"/PATENTS*; do \
            if [ -f "$notice" ]; then \
                install -Dm644 "$notice" "$licenses/$module/${notice##*/}"; \
            fi; \
        done; \
        test -d "$licenses/$module"; \
    done < /tmp/audio-gateway-modules; \
    install -m644 /usr/share/common-licenses/Apache-2.0 "$licenses/gopkg.in/yaml.v3/Apache-2.0"

FROM debian:trixie-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates ffmpeg \
    && rm -rf /var/lib/apt/lists/* \
    && install -d -m 0700 -o 10001 -g 10001 /var/lib/audio-gateway/keys

COPY --from=build /out/audio-gateway /usr/local/bin/audio-gateway
COPY --from=build /out/licenses/ /usr/share/doc/audio-gateway/licenses/

USER 10001:10001
EXPOSE 8086
ENTRYPOINT ["/usr/local/bin/audio-gateway"]
CMD ["serve", "-config", "/etc/audio-gateway/config.yaml"]
