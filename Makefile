-include .env

docker_run:
	docker compose up -d

docker_log:
	docker compose logs -f

docker_down:
	docker compose down

frontend_rebuild:
	docker compose up -d --build --renew-anon-volumes frontend

frontend_format:
	cd frontend && npm run format

frontend_lint:
	cd frontend && npm run lint

frontend_check:
	cd frontend && npm run check

sql_shell: 
	docker compose exec db mysql -u root -p

mig_create:
	docker compose run --rm migrate create -ext sql -dir /migrations -seq ${NAM}

mig_up:
	docker compose run --rm migrate -path=/migrations -database="mysql://${MYSQL_USER}:${MYSQL_PASSWORD}@tcp(db:3306)/jtt?charset=utf8mb4" up

mig_rollback:
	docker compose run --rm migrate -path=/migrations -database="mysql://${MYSQL_USER}:${MYSQL_PASSWORD}@tcp(db:3306)/jtt?charset=utf8mb4" down ${NUM}

mig_force:
	docker compose run --rm migrate -path=/migrations -database="mysql://${MYSQL_USER}:${MYSQL_PASSWORD}@tcp(db:3306)/jtt?charset=utf8mb4" force ${V}
