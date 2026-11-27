FROM golang:1.22-alpine
WORKDIR /app
RUN apk add --no-cache build-base
COPY go.mod ./
RUN go get github.com/mattn/go-sqlite3
RUN go mod download
COPY main.go ./
RUN CGO_ENABLED=1 GOOS=linux go build -o app .
CMD ["./app"]