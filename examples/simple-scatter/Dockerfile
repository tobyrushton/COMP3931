FROM golang:1.26 AS builder
WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download


COPY /program/container ./container
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o job ./container

ENTRYPOINT ["/app/job"]

FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/job /job
ENTRYPOINT ["/job"]