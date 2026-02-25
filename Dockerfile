FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /pingpong ./cmd/pingpong
FROM alpine:latest
WORKDIR /app
COPY --from=builder /pingpong /app/pingpong
EXPOSE 50051
EXPOSE 9091
CMD ["/app/pingpong", "-port", "50051"]