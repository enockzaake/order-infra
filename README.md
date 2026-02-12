# Infra

Monorepo with backend (Go) and web (Next.js) apps.

## Structure

```
infra/
├── apps/
│   ├── backend/    # Go API (Order Fulfillment)
│   └── web/        # Next.js frontend
├── docker-compose.yml
└── Makefile
```

## Backend

```bash
cd apps/backend
make build
make run
make test
```

## Web

```bash
cd apps/web
npm install
npm run dev
```

## Full stack (Postgres, RabbitMQ, Kafka, Backend)

From repo root:

```bash
make compose-up
```

Backend runs at http://localhost:8080

## Note

If an old `web/` folder exists at repo root, remove it manually (`rm -rf web` or `Remove-Item web -Recurse`). The app lives in `apps/web/`.
