FROM golang:1.22 as builder
WORKDIR /app
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -o /out/server ./cmd/server && \
    go build -o /out/proxy  ./cmd/proxy

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=builder /out/server /app/server
COPY --from=builder /out/proxy /app/proxy
COPY configs/example.yaml /app/config.yaml
EXPOSE 6380 9102
CMD ["/app/server", "-config", "/app/config.yaml"]
