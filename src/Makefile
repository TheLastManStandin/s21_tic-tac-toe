COMPOSE ?= docker compose

.DEFAULT_GOAL := help
.PHONY: help up down logs e2e e2e-auth

help:
	@printf '%s\n' \
		'up        Собрать и запустить приложение и PostgreSQL' \
		'down      Остановить приложение и PostgreSQL, сохранив данные' \
		'logs      Следить за логами приложения и PostgreSQL' \
		'e2e       Запустить все HTTP-тесты в отдельной среде' \
		'e2e-auth  Запустить HTTP-тесты авторизации с короткими TTL'

up:
	$(COMPOSE) up --build --detach --wait

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs --follow

e2e: E2E_PROJECT_PREFIX := ap4-e2e
e2e-auth: E2E_PROJECT_PREFIX := ap4-auth

e2e e2e-auth:
	@set -eu; \
	mkdir -p logs; \
	project="$(E2E_PROJECT_PREFIX)-$$(date +%s%N)"; \
	set -- --project-name "$$project" --file docker-compose.test.yml; \
	if [ "$@" = e2e-auth ]; then \
		set -- "$$@" --file docker-compose.auth-test.yml; \
	fi; \
	cleanup() { \
		status=$$1; shift; \
		$(COMPOSE) "$$@" logs --no-color --timestamps app > "logs/$$project-app.log" 2>&1 || true; \
		if [ "$@" = e2e-auth ]; then \
			$(COMPOSE) "$$@" logs --no-color --timestamps tests > "logs/$$project-tests.log" 2>&1 || true; \
		fi; \
		cleanup_status=0; \
		$(COMPOSE) "$$@" down --volumes --remove-orphans --rmi local || cleanup_status=$$?; \
		if [ "$$status" -eq 0 ]; then status=$$cleanup_status; fi; \
		exit "$$status"; \
	}; \
	trap 'cleanup "$$?" "$$@"' EXIT; \
	trap 'exit 130' INT; \
	trap 'exit 143' TERM; \
	$(COMPOSE) "$$@" up --build --abort-on-container-exit --exit-code-from tests --attach tests
