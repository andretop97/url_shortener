FROM golang:1.26.2 AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /url_shortener ./cmd/api

FROM alpine:3.21

RUN apk --no-cache add curl

COPY --from=builder /url_shortener /url_shortener

COPY migrations /migrations

EXPOSE 8080

CMD [ "/url_shortener" ]