migrate:
	tern migrate --config migrations/tern.conf --migrations migrations/

up:
	docker compose up -d

down:
	docker compose down

restart:
	make down
	make up