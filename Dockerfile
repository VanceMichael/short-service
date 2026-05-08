FROM golang:1.26-alpine AS builder

WORKDIR /app

ENV GOPROXY=https://goproxy.cn,direct
ENV GOSUMDB=off
ENV GOFLAGS=-mod=mod

RUN apk add --no-cache curl

COPY go.mod go.sum ./

RUN for i in 1 2 3 4 5; do \
      echo "Attempt $i to download dependencies..." && \
      go mod download && break || \
      (echo "Attempt $i failed, waiting before retry..." && sleep 5); \
    done

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o short-service ./cmd/short-service/main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

COPY --from=builder /app/short-service .

EXPOSE 8080

CMD ["./short-service"]
