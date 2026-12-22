# ProjectSphere

Multi-tenant team and resource management: Angular, Go (Gin, Ent) and PostgreSQL.

## Run with Docker
    cp .env.example .env      # then change the passwords and JWT_SECRET
    docker compose up --build -d
    docker compose exec api ./seed

Open http://localhost:4300 and sign in with SUPER_ADMIN_EMAIL and SUPER_ADMIN_PASSWORD from .env.

## Run for development
    docker compose up -d db
    cd backend && go run ./cmd/seed && go run ./cmd/api
    cd frontend && npm install && npm start      # http://localhost:4200

## Test
    cd backend && go test ./... -p 1 -count=1
    cd frontend && npm test -- --watch=false

## Roles
Super Admin manages organizations. Organization Admin manages people and reads the audit log.
Project Manager manages projects and tasks. Team Member works on assigned tasks.

## Layout
- backend: handler, service, repository, Ent
- frontend: Angular application
- docs: decisions, ER diagram, screenshots
