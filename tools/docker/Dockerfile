ARG WEB=embed

FROM alpine:3.21 AS web-embed
COPY app/panes/dist /dist

FROM alpine:3.21 AS web-none
RUN mkdir /dist

FROM web-${WEB} AS web

FROM golang:1.26-trixie AS git-extension
ARG WASM_TOOLS_VERSION=1.263.0
ARG WKG_VERSION=0.16.3
ARG WIT_BINDGEN_VERSION=0.53.1
ARG TINYGO_VERSION=0.44.0
RUN apt-get update && apt-get install -y --no-install-recommends bash make curl ca-certificates python3 \
    && curl -fsSL "https://github.com/tinygo-org/tinygo/releases/download/v${TINYGO_VERSION}/tinygo_${TINYGO_VERSION}_$(dpkg --print-architecture).deb" -o /tmp/tinygo.deb \
    && apt-get install -y /tmp/tinygo.deb \
    && rm -rf /tmp/tinygo.deb /var/lib/apt/lists/*
ENV CARGO_HOME=/usr/local/cargo
ENV PATH=/usr/local/cargo/bin:$PATH
RUN curl -fsSL https://raw.githubusercontent.com/cargo-bins/cargo-binstall/main/install-from-binstall-release.sh | bash \
    && cargo-binstall --no-confirm --locked --disable-strategies compile "wasm-tools@${WASM_TOOLS_VERSION}" "wkg@${WKG_VERSION}" "wit-bindgen-cli@${WIT_BINDGEN_VERSION}"
COPY --from=oven/bun:1 /usr/local/bin/bun /usr/local/bin/bun
COPY --from=node:22-trixie-slim /usr/local/bin/node /usr/local/bin/node
COPY --from=node:22-trixie-slim /usr/local/lib/node_modules /usr/local/lib/node_modules
RUN ln -s bun /usr/local/bin/bunx && ln -s ../lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm
WORKDIR /src
COPY tools/scripts/artifact.sh tools/scripts/artifact.sh
COPY api/Makefile api/Makefile
COPY api/tests/flows/flows.mk api/tests/flows/flows.mk
COPY api/wit api/wit
COPY app/Makefile app/Makefile
COPY app/panes app/panes
COPY extensions/guest extensions/guest
COPY extensions/git extensions/git
RUN (cd app/panes && bun install --frozen-lockfile) \
    && make -C api wit-package \
    && make -C app pane-sdk \
    && make -C extensions/git pack \
    && version=$(sed -n 's/^version:[[:space:]]*\([^[:space:]#]*\).*/\1/p' extensions/git/crowbar.extension.yaml) \
    && sha=$(tools/scripts/artifact.sh publish extension git "$version" ".artifacts/.work/git/package/git-$version.crowbar-ext") \
    && printf 'name=git\nversion=%s\nsha256=%s\n' "$version" "$sha" >bundled-extensions.lock

FROM golang:1.26-alpine AS builder
ARG WEB

WORKDIR /build/api
COPY api/go.mod api/go.sum ./
COPY api/third_party ./third_party
RUN go mod download

COPY api/ ./
COPY tools/scripts/artifact.sh /build/tools/scripts/artifact.sh
COPY --from=git-extension /src/.artifacts/git /build/.artifacts/git
COPY --from=git-extension /src/bundled-extensions.lock ./bundled-extensions.lock
RUN apk add --no-cache bash make && make witbind bundle-git
COPY --from=web /dist ./cmd/crowbar/web/dist

RUN [ "$WEB" = none ] || find cmd/crowbar/web/dist -type f \( -name '*.js' -o -name '*.mjs' -o -name '*.css' -o -name '*.html' -o -name '*.json' -o -name '*.svg' -o -name '*.wasm' -o -name '*.ttf' \) -size +1k -exec gzip -k -n -9 {} +

RUN TAGS=gitBundle; [ "$WEB" = none ] && TAGS=noEmbed,gitBundle; \
    CGO_ENABLED=0 go build -tags "$TAGS" -o /crowbar ./cmd/crowbar \
    && go version -m /crowbar | grep -E -- '-tags=.*gitBundle'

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
