.PHONY: run test proto db-up db-down db-logs

proto:
	protoc \
		--go_out=. \
		--go_opt=module=choice \
		--go-grpc_out=. \
		--go-grpc_opt=module=choice \
		proto/product.proto

run:
	go run ./cmd/choice

test:
	go test ./...

db-up:
	docker compose up -d postgres

db-down:
	docker compose down

db-logs:
	docker compose logs -f postgres
