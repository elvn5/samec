COMPOSE_DEV = docker compose -f docker-compose.yml -f docker-compose.dev.yml

.PHONY: help up down logs ps test test-api test-bot test-web test-mobile tidy web-dev admin-dev backup restore

help:
	@echo "up | down | logs | ps          - local docker stack"
	@echo "test                           - run all tests"
	@echo "web-dev | admin-dev            - Angular dev servers (needs API on :8080)"
	@echo "backup | restore FILE=...      - manual DB backup / restore"

up:
	$(COMPOSE_DEV) up -d --build

down:
	$(COMPOSE_DEV) down

logs:
	$(COMPOSE_DEV) logs -f --tail=100

ps:
	$(COMPOSE_DEV) ps

tidy:
	cd services/api && go mod tidy
	cd services/bot && go mod tidy

test: test-api test-bot test-web

test-api:
	cd services/api && go vet ./... && go test -race ./...

test-bot:
	cd services/bot && go vet ./... && go test -race ./...

test-web:
	cd web && npm ci && npx ng test web && npx ng test admin

test-mobile:
	cd mobile && ./gradlew :composeApp:testDebugUnitTest

web-dev:
	cd web && npx ng serve web

admin-dev:
	cd web && npx ng serve admin

backup:
	$(COMPOSE_DEV) exec backup /usr/local/bin/backup.sh

restore:
	$(COMPOSE_DEV) exec backup /usr/local/bin/restore.sh /backups/$(FILE)
