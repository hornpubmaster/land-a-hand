FROM golang:1.25.6-alpine3.23
WORKDIR /usr/src/catalog-service

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -v -o /usr/local/bin/catalog-service ./cmd/catalog-service

CMD ["catalog-service"]
