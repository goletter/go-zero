FROM goletter/go-base:1.0 AS builder

ARG SERVICE
ARG ENTRY
ARG ENTRY_NAME

WORKDIR /app

# 1. 先只复制 go.mod 和 go.sum（利用缓存）
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o /app/${ENTRY_NAME} ./${SERVICE}/${ENTRY}

FROM alpine:3.18
RUN apk add --no-cache ca-certificates

WORKDIR /app
ARG SERVICE
ARG ENTRY
ARG ENTRY_NAME
ENV SERVICE=${SERVICE}
ENV ENTRY_NAME=${ENTRY_NAME}
ENV ENTRY=${ENTRY}

COPY --from=builder /app/${ENTRY_NAME} .
COPY $SERVICE/etc ./etc

ENTRYPOINT ["/bin/sh", "-c", "exec /app/${ENTRY_NAME} -f /app/etc/${ENTRY%.*}.yaml"]
# docker build --build-arg SERVICE=order/api --build-arg ENTRY=order.go --build-arg ENTRY_NAME=order-api -t order-api .
# docker build --build-arg SERVICE=order/rpc --build-arg ENTRY=order.go --build-arg ENTRY_NAME=order-rpc -t order-rpc .
# docker compose up -d --build order-api