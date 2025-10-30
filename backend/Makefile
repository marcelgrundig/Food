NAME=GRPTemplate
REPOSITORY=github.com/marcelgrundig/${NAME}

install:
	go mod download

run:
	go run ./cmd/api

reset:
	go run cmd/migrate/main.go down
	go run cmd/migrate/main.go up
	go run ./cmd/api

migrate_down:
	go run cmd/migrate/main.go down

migrate_up:
	go run cmd/migrate/main.go up

status:
	go run cmd/migrate/main.go status