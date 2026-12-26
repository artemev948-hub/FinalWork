FROM golang:1.26.3 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY main.go ./
COPY pkg ./pkg
COPY web ./web
RUN CGO_ENABLED=0 GOOS=linux go build -o /main .

FROM alpine:3.23

WORKDIR /app

COPY --from=builder /main /main
COPY --from=builder /app/web ./web

RUN mkdir -p /data

ENV TODO_PORT=7540
ENV TODO_DBFILE=/data/scheduler.db

EXPOSE 7540

CMD ["/main"]
