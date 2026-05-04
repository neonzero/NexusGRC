dev:
	docker compose up --build

build:
	npm run build
	docker compose build

test:
	npm test

e2e:
	npm run e2e

lint:
	npm --prefix apps/web run lint

migrate:
	docker compose up -d postgres
	docker compose run --rm api /app/nexusgrc-api --migrate-only

seed:
	npm run demo:reset

demo-reset:
	npm run demo:reset

generate:
	npm run generate

clean:
	docker compose down -v
