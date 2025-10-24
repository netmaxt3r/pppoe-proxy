# Stage 1: Build the Go application
FROM golang:1.25.3-alpine AS builder
WORKDIR /app
COPY src/go.mod ./
RUN go mod download
COPY src/ .

RUN CGO_ENABLED=0 go build -o gopxy .


FROM alpine:latest AS runner
WORKDIR /
COPY --from=builder /app/gopxy .

ENTRYPOINT ["/gopxy"]