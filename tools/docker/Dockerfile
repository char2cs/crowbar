ARG WEB=embed

FROM alpine:3.21 AS web-embed
COPY app/panes/dist /dist

FROM alpine:3.21 AS web-none
RUN mkdir /dist

FROM web-${WEB} AS web

FROM golang:1.26-alpine AS builder
ARG WEB

WORKDIR /build/api
COPY api/go.mod api/go.sum ./
RUN go mod download

COPY api/ ./
COPY tools/scripts/artifact.sh /build/tools/scripts/artifact.sh
COPY .artifacts/git/ /build/.artifacts/git/
RUN apk add --no-cache bash make && make bundle-git
COPY --from=web /dist ./cmd/crowbar/web/dist

RUN [ "$WEB" = none ] || find cmd/crowbar/web/dist -type f \( -name '*.js' -o -name '*.mjs' -o -name '*.css' -o -name '*.html' -o -name '*.json' -o -name '*.svg' -o -name '*.wasm' -o -name '*.ttf' \) -size +1k -exec gzip -k -n -9 {} +

RUN TAGS=""; [ "$WEB" = none ] && TAGS=noEmbed; \
    CGO_ENABLED=0 go build -tags "$TAGS" -o /crowbar ./cmd/crowbar

FROM alpine:3.21
RUN apk add --no-cache ca-certificates git openssh-client tini \
    && adduser -D -h /home/crowbar -s /bin/sh crowbar \
    && install -d -o crowbar -g crowbar -m 700 /home/crowbar/.crowbar \
    && install -d -o crowbar -g crowbar -m 755 /home/crowbar/projects

COPY --from=builder /crowbar /usr/local/bin/crowbar

USER crowbar
ENV HOME=/home/crowbar \
    CROWBAR_HOME=/home/crowbar/.crowbar \
    GIT_CONFIG_GLOBAL=/home/crowbar/.crowbar/gitconfig
WORKDIR /home/crowbar

VOLUME /home/crowbar/.crowbar
VOLUME /home/crowbar/projects

EXPOSE 3737

ENTRYPOINT ["/sbin/tini", "--", "crowbar", "serve", "--host", "tcp://0.0.0.0:3737"]
