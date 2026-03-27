PROTO_DIR=api/proto
PROTO_OUT=api/gen

.PHONY: proto test lint bench run docker-up docker-down

proto:
	protoc --proto_path=$(PROTO_DIR) --go_out=$(PROTO_OUT) --go_opt=paths=source_relative --go-grpc_out=$(PROTO_OUT) --go-grpc_opt=paths=source_relative $(PROTO_DIR)/gossipguard/v1/service.proto

test:
	go test ./...

bench:
	go test ./... -bench=. -benchmem

run:
	go run ./cmd/server --config configs/dev.yaml

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down -v
