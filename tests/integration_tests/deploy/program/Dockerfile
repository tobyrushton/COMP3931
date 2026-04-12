FROM golang:1.26
WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download


COPY /container ./container
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o job ./container

ENTRYPOINT ["/app/job"]