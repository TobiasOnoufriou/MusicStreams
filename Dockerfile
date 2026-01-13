FROM golang:1.25.4 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY config.yml .

RUN CGO_ENABLED=0 GOOS=linux go build -o /music

FROM alpine:3.18
RUN apk add --no-cache ca-certificates


COPY --from=builder /music /music
COPY --from=builder /app/config.yml /config.yml

EXPOSE 8080
CMD ["/music"]
