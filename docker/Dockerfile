FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY . .

RUN apk add --no-cache git && \
    go mod init projeto-korp && \
    go get github.com/prometheus/client_golang/prometheus@v1.20.5 && \
    go get github.com/prometheus/client_golang/prometheus/promhttp@v1.20.5 && \
    go mod tidy && \
    go build -o http-server-projeto-korp app/main.go

FROM alpine:latest
RUN apk add --no-cache tzdata

WORKDIR /root/

COPY --from=builder /app/http-server-projeto-korp .

EXPOSE 8080

CMD ["./http-server-projeto-korp"]