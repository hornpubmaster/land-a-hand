PROTOC_GEN_GO := $(shell go env GOPATH)/bin/protoc-gen-go
PROTOC_GEN_GO_GRPC := $(shell go env GOPATH)/bin/protoc-gen-go-grpc

.PHONY: proto-tools
proto-tools:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

.PHONY: proto-generate-catalog
proto-generate-catalog:
	PATH="$(shell go env GOPATH)/bin:$$PATH" protoc -I . \
		--go_out=catalog-service --go_opt=paths=source_relative \
		--go-grpc_out=catalog-service --go-grpc_opt=paths=source_relative \
		proto/catalog/v1/catalog.proto

.PHONY: proto-generate-order
proto-generate-order:
	PATH="$(shell go env GOPATH)/bin:$$PATH" protoc -I . \
		--go_out=order-service --go_opt=paths=source_relative \
		--go-grpc_out=order-service --go-grpc_opt=paths=source_relative \
		proto/order/v1/order.proto

.PHONY: proto-generate
proto-generate: proto-generate-catalog proto-generate-order
