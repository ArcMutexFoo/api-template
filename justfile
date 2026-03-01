set dotenv-load
set dotenv-filename := ".env"

# Run the project
dev:
	go run ./cmd/api/main.go

[group("migration")]
migrate migrationName:
	echo {{migrationName}}

