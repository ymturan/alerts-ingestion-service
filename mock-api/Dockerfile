FROM golang:1.24-alpine

WORKDIR /app

# Skip copying go.sum
COPY go.mod ./
RUN go mod tidy

COPY . .
RUN go build -o app

CMD ["./app"]
