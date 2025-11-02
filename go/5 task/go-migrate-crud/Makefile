DB_DSN := sqlite://tasks.db

migrate-new:
	migrate create -ext sql -dir migrations -seq $(name)

migrate:
	migrate -database $(DB_DSN) -path migrations up

migrate-down:
	migrate -database $(DB_DSN) -path migrations down

run:
	go run cmd/app/main.go

.PHONY: migrate-new migrate migrate-down run