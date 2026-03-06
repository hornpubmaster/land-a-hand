FROM golang:1.25.6-alpine3.23
WORKDIR /usr/src/provider-service

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -v -o /usr/local/bin/provider-service ./cmd/provider-service

CMD ["provider-service"]