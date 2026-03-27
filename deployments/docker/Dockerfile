FROM golang:1.25.4 AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/gossip-guard ./cmd/server

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=builder /out/gossip-guard /app/gossip-guard
COPY --from=builder /src/configs /app/configs
COPY --from=builder /src/scripts /app/scripts

ENTRYPOINT ["/app/gossip-guard"]
