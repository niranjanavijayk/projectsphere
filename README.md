# ProjectSphere

A multi-tenant team and resource management platform. Each organization gets a private workspace for projects, tasks, files and people.

**Stack:** Angular, TypeScript, SCSS, Go, Gin, Ent, PostgreSQL, Docker, GitHub Actions.

## Features
- Sign-in with role-based navigation and route guards
- Organization management, with activation and deactivation
- People, projects, members and a task board
- Task comments, attachments and in-app notifications
- Dashboards and an audit log

## Roles
| Role | Can do |
|---|---|
| Super Admin | Manage organizations and view platform totals; no access to their business data |
| Organization Admin | Manage people, projects and tasks; read the audit log |
| Project Manager | Manage their projects, members and tasks |
| Team Member | View assigned tasks, change status, comment and upload |

## Architecture
```mermaid
flowchart LR
  A[Angular and nginx] -->|HTTP with JWT| M[Gin middleware]
  M --> H[Handler] --> S[Service] --> R[Repository] --> E[Ent] --> P[(PostgreSQL)]
  S --> F[(Upload volume)]
```
All organizations share one database and schema. Every tenant-owned row has a `tenant_id`, taken only from the verified token, never from the client. Another organization's record returns 404.

See [decisions](docs/DECISIONS.md), [ER diagram](docs/ER_DIAGRAM.md) and [problems log](docs/PROBLEMS_LOG.md).

## Run with Docker
    cp .env.example .env
Set your own `DB_PASSWORD`, `JWT_SECRET` (at least 12 characters) and Super Admin password, then:

    docker compose up --build -d
    docker compose exec api ./seed

Open http://localhost:4300 and sign in with the Super Admin values from `.env`.

## Run for development
    docker compose up -d db
    cd backend && go run ./cmd/seed && go run ./cmd/api
    cd frontend && npm install && npm start

## Tests
    cd backend && go test ./... -p 1 -count=1
    cd frontend && npm test -- --watch=false

CI runs these and builds the Docker images on every push.

## API
| Area | Routes |
|---|---|
| Sign-in | `/auth/login`, `/auth/me`, `/auth/logout` |
| Platform | `/admin/tenants`, `/admin/dashboard`, `/admin/activity` |
| People | `/users` |
| Projects | `/projects`, `/projects/:id/members`, `/projects/:id/tasks` |
| Tasks | `/tasks`, `/my/tasks`, `/tasks/:id/comments`, `/tasks/:id/attachments` |
| Other | `/notifications`, `/audit-logs`, `/dashboard`, `/health` |

Lists accept `page`, `page_size`, `q`, `sort`, `order` and filters.

## Security
- bcrypt password hashes and expiring JWTs
- Role checks on routes and ownership checks in services
- Tenant filtering in every repository query
- Login limit of 10 failures per minute per address
- Security headers and request size limits
- Uploads limited to 10 MB, with type checks and random stored names

## Known limitations and next steps
- The login limit is held in memory, so it covers one API instance.
- The token is kept in session storage, which a script injection could read.
- Screens load up to 100 items and do not yet have paging controls.
- To add: refresh tokens, object storage, API documentation, end-to-end and load tests.

## Screenshots
### Super Admin sign-in
![Super Admin sign-in](docs/screenshots/C04_login_super_admin.png)

### Organization Admin sign-in
![Organization Admin sign-in](docs/screenshots/C05_login_org_admin.png)

### Wrong role is refused
![Wrong role is refused](docs/screenshots/C09_wrong_role_403.png)

### Tenant isolation
![Tenant isolation](docs/screenshots/C10_tenant_isolation_404.png)

### Validation
![Validation](docs/screenshots/C11_validation_error_400.png)

### Search and paging
![Search and paging](docs/screenshots/C12_pagination_search.png)

### File upload and download
![File upload and download](docs/screenshots/C13_file_upload_download.png)

### Audit log
![Audit log](docs/screenshots/C18_audit_log_response.png)

### Dashboard figures
![Dashboard figures](docs/screenshots/C20_dashboard_stats.png)

### Database indexes
![Database indexes](docs/screenshots/B04_indexes.png)

### Query plan
![Query plan](docs/screenshots/B05_explain_analyze.png)

### Tests passing
![Tests passing](docs/screenshots/D01_go_test_pass.png)

### Coverage
![Coverage](docs/screenshots/D02_coverage_report.png)
