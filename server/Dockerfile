# syntax=docker/dockerfile:1

FROM golang:1.22-bookworm AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ingest ./cmd/ingest

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --system --uid 10001 --no-create-home appuser
WORKDIR /app
COPY --from=build /out/ingest /app/ingest
COPY migrations /app/migrations
USER appuser
ENV MIGRATIONS_PATH=migrations
EXPOSE 9000/udp
ENTRYPOINT ["/app/ingest"]
