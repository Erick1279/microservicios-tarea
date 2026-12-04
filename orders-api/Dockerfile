FROM golang:1.22-alpine
WORKDIR /app
RUN apk add --no-cache build-base
COPY go.mod ./
COPY main.go ./
RUN go mod tidy
RUN CGO_ENABLED=1 GOOS=linux go build -o app .
CMD ["./app"]