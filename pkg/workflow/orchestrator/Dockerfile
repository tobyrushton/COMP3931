FROM golang:1.26
WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download


COPY / ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o engine ./pkg/workflow/orchestrator/cmd/main.go

ENTRYPOINT ["/app/engine"]