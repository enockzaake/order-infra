# Root Makefile - full stack (postgres, rabbitmq, kafka, backend)

.PHONY: compose-up compose-down compose-logs

compose-up:
	docker compose up -d

compose-down:
	docker compose down

compose-logs:
	docker compose logs -f app
