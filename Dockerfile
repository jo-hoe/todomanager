# syntax=docker/dockerfile:1

# Build stage — compiles a fully static binary with no CGO dependencies.
FROM golang:1.27-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG CMD=todomanager
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/app ./cmd/${CMD}

# Runtime stage — distroless static:nonroot provides:
#   - CA certificates for TLS calls to api.todoist.com
#   - UID 65532 (nonroot) so the container never runs as root
#   - No shell, no package manager — minimal attack surface
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
USER 65532:65532
ENTRYPOINT ["/app"]
