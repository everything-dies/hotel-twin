FROM --platform=$BUILDPLATFORM golang:1.27-bookworm AS builder
ARG TARGETOS=linux
ARG TARGETARCH
WORKDIR /src
ENV CGO_ENABLED=0 GOWORK=off
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /out/host ./cmd/host && \
    GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

FROM builder AS devjwks-builder
ARG TARGETOS=linux
ARG TARGETARCH
RUN GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /out/devjwks ./cmd/devjwks

FROM gcr.io/distroless/static-debian12:nonroot AS devjwks
COPY --from=devjwks-builder /out/devjwks /app/devjwks
USER 65532:65532
ENTRYPOINT ["/app/devjwks"]

FROM gcr.io/distroless/static-debian12:nonroot AS production
COPY --from=builder /out/host /app/host
COPY --from=builder /out/migrate /app/migrate
COPY deploy/flags/dataset.json /app/flags/dataset.json
USER 65532:65532
EXPOSE 8080 9090
ENTRYPOINT ["/app/host"]
