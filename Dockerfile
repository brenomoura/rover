FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o rover-cli ./cmd/cli

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/rover-cli .
ENTRYPOINT ["./rover-cli"]
