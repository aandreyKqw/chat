include .env
export

start:
	@cd cmd && go run .

up:
	@cd iternal/ && \
	migrate -path migrations -database ${DB_CONN} up

down:
	@cd iternal/ && \
	migrate -path migrations -database ${DB_CONN} down

ver:
	@cd iternal/ && \
	migrate -path migrations -database ${DB_CONN} version