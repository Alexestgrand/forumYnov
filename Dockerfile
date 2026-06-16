# Build
FROM golang:1.22-alpine AS builder

WORKDIR /build

COPY back/go.mod back/go.sum ./
RUN go mod download

COPY back/ ./
RUN go build -o forum ./cmd/server

# Runtime
FROM alpine:3.19

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /build/forum .
COPY front/ ./front/

RUN mkdir -p /app/data /app/front/static/uploads

ENV PORT=8080
ENV DB_PATH=/app/data/forum.db
ENV TEMPLATES_PATH=/app/front/templates
ENV STATIC_PATH=/app/front/static

EXPOSE 8080

CMD ["./forum"]
