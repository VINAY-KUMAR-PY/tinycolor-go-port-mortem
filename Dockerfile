FROM golang:1.22-alpine AS build

WORKDIR /src
COPY go.mod ./
COPY tinycolor ./tinycolor
COPY cmd/tinycolor ./cmd/tinycolor
COPY tests ./tests
RUN CGO_ENABLED=0 go test ./... && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/tinycolor ./cmd/tinycolor

FROM scratch
COPY --from=build /out/tinycolor /tinycolor
ENTRYPOINT ["/tinycolor"]
