# Крок 1: Збираємо бінарник у важкому образі з Go
FROM golang:1.26 AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o myapp ./cmd/api/main.go

# Крок 2: Переносимо ТІЛЬКИ бінарник у порожній образ
FROM scratch as scratch
COPY --from=builder /app/myapp /myapp
ENTRYPOINT ["/myapp"]

FROM alpine:latest as alpine

WORKDIR /app
#
## Копіюємо системні сертифікати та часові пояси з першого етапу
#COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
#COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
#
COPY --from=builder /app/myapp .

CMD ["./myapp"]