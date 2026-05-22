FROM golang:1.22-alpine AS build
ARG VERSION=dev
ARG BUILD_YEAR

WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN build_year="${BUILD_YEAR:-$(date -u +%Y)}" && \
    CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-X fanout-relay/internal/buildinfo.Version=${VERSION} -X fanout-relay/internal/buildinfo.BuildYear=${build_year}" \
    -o /out/fanout-relay \
    ./cmd/proxy

FROM alpine:3.20

RUN adduser -D -H -u 10001 appuser
WORKDIR /app
COPY --from=build /out/fanout-relay /usr/local/bin/fanout-relay
COPY config.example.yml /app/config.yml
USER appuser
EXPOSE 8080
ENTRYPOINT ["fanout-relay"]
CMD ["--config", "/app/config.yml"]
