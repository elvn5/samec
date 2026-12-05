# syntax=docker/dockerfile:1
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/bot ./cmd/bot

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/bot /app/bot
USER nonroot:nonroot
EXPOSE 8081
HEALTHCHECK --interval=15s --timeout=3s CMD ["/app/bot", "-healthcheck"]
ENTRYPOINT ["/app/bot"]
