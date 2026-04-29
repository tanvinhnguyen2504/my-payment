FROM golang:1.22-alpine
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go install github.com/githubnemo/CompileDaemon@latest

ENTRYPOINT ["CompileDaemon", "-build=go build -o build/my-payment ./cmd/server/main.go", "-command=./build/my-payment"]
