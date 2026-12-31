module github.com/jhonsferg/corelog/modules/authorization

go 1.27.5

require (
	github.com/caarlos0/env/v11 v11.4.2 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	github.com/joho/godotenv v1.5.1 // indirect
	github.com/stretchr/testify v1.12.1 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)

require (
	github.com/google/uuid v1.6.0
	github.com/jackc/pgx/v5 v5.14.1
	github.com/jhonsferg/corelog/platform v0.0.0
	github.com/jmoiron/sqlx v1.4.0
)

replace github.com/jhonsferg/corelog/platform => ../../platform
