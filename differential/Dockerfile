FROM node:24.17.0-bookworm-slim AS node

FROM golang:1.26.5-bookworm
COPY --from=node /usr/local/ /usr/local/
WORKDIR /work

LABEL org.opencontainers.image.title="TinyColor Phase 2 differential toolchain"
LABEL org.opencontainers.image.description="Pinned Go 1.26.5 and Node.js 24.17.0 differential environment"
