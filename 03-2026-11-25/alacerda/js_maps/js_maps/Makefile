.PHONY: up down logs exploit

up:
	docker compose up --build -d

down:
	docker compose down

logs:
	docker compose logs -f

exploit:
	node exploit/solve.mjs
