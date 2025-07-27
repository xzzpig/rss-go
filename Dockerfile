FROM golang:1.24-alpine AS builder
ARG TARGETOS
ARG TARGETARCH

WORKDIR /app
ENV GOPROXY=https://goproxy.io,direct

# RUN apk add --no-cache git gcc musl-dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} go build -a -installsuffix cgo -ldflags="-s -w" -o rss-go .

FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata && \
    mkdir -p /app/plugins-local /app/plugins-remote

WORKDIR /app

COPY --from=builder /app/rss-go .

EXPOSE 8080

# VOLUME ["/app/config", "/app/plugins-local", "/app/plugins-remote"]

ENTRYPOINT ["/app/rss-go"]

CMD ["serve"]
