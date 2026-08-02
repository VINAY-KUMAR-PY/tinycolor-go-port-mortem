FROM denoland/deno:bin-1.46.3 AS deno
FROM node:24.17.0-bookworm-slim AS node

FROM golang:1.22.12-bookworm
COPY --from=node /usr/local/ /usr/local/
COPY --from=deno /deno /usr/local/bin/deno
WORKDIR /src

LABEL org.opencontainers.image.title="TinyColor unchanged-suite bridge toolchain"
LABEL org.opencontainers.image.description="Test-only Go 1.22.12, Node 24.17.0 and Deno 1.46.3 environment"

ENTRYPOINT ["node", "tests/original-bridge/runner.cjs"]
