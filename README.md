# ProjectSphere

A multi-tenant team and resource management platform. Each organization gets a private workspace for projects, tasks, files and people.

**Stack:** Angular, TypeScript, SCSS, Go, Gin, Ent, PostgreSQL, Docker, GitHub Actions.

## Features
- Sign-in with role-based navigation and route guards
- Organization management, with activation and deactivation
- People, projects, members and a task board
- Task comments, attachments and in-app notifications
- Dashboards and an audit log
- Form validation, password confirmation and show/hide controls, and recent sign-in email suggestions

## Documentation
- [Software Requirements Specification](docs/SRS.md)
- [Software Development Life Cycle](docs/SDLC.md)
- [Postman collection](docs/ProjectSphere.postman_collection.json): import into Postman and set the password variables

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
    cd frontend && npm run e2e

The end-to-end test uses Playwright; it needs the app running and E2E_EMAIL and E2E_PASSWORD set. CI runs the first two and builds the Docker images on every push.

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

## System design

### Request flow
```mermaid
sequenceDiagram
  participant U as Angular
  participant M as Middleware
  participant S as Service
  participant D as PostgreSQL
  U->>M: Request with JWT
  M->>M: Verify token and role
  M->>S: User ID, role, tenant ID
  S->>S: Check permission on the record
  S->>D: Query filtered by tenant ID
  D-->>U: Result, or 404 if not in this tenant
```

### Layers
- **Handler:** reads the request and writes the response.
- **Service:** business rules and permission checks.
- **Repository:** database queries, always scoped to the tenant.

### Deployment
Docker Compose runs three containers: nginx with the Angular build, the Go API and PostgreSQL. Database data and uploads live in volumes.

### Scaling path
| Limit today | Change when it matters | Cost |
|---|---|---|
| Files on a local volume | Object storage, before adding API instances | Another service to secure |
| Login limit held in memory | Shared store such as Redis | Network call on sign-in |
| Tenant filtering in code only | PostgreSQL row-level security as a second barrier | More migration and test work |
| Notifications written during the request | Background queue | Delayed delivery and retries |

## Security
| Threat | Protection |
|---|---|
| Reading another organization's data | Tenant ID comes from the token; queries filter by it; returns 404 |
| Using a higher role's actions | Route role checks and record checks in services |
| Password theft from the database | bcrypt hashes |
| Password guessing | 10 failed sign-ins per minute per address |
| Malicious upload | 10 MB limit, type checks, random stored names, served as downloads |
| Oversized requests | 1 MB limit on non-upload requests |
| Browser attacks | `nosniff`, frame denial and referrer policy headers |

**Remaining risks:** a token in session storage can be read by injected script, and an issued token cannot be revoked on logout. Shorter lifetimes with refresh tokens would reduce this.

## Testing
| Level | What it covers | Command |
|---|---|---|
| Backend unit | Passwords, tokens, configuration, request ID, login limit | `go test ./...` |
| Backend API | Roles, tenant isolation, collaboration, attachments, dashboards | `go test ./... -p 1 -count=1` |
| Frontend unit | Authentication, shared behaviour, password and field rules | `npm test -- --watch=false` |
| End to end | Organization Admin signs in and creates a project | `npm run e2e` |
| Pipeline | `go vet`, tests, Angular build, Docker images | GitHub Actions on every push |

Database tests need PostgreSQL running. Frontend coverage is still partial: there is one end-to-end scenario and no load tests. The end-to-end test needs the app running and `E2E_EMAIL` and `E2E_PASSWORD` set to an Organization Admin with at least one Project Manager.

## Performance
- Composite indexes support the common tenant-scoped filters.
- List APIs are paginated on the server. Most screens load up to 100 items and have no paging controls yet.
- The database connection pool is capped at 25.
- Angular feature routes load only when visited.
- Query plan evidence is in the screenshots below. No load test has been run, so no response-time figures are claimed.

## Technical decisions
| Decision | Why | Alternative | Trade-off |
|---|---|---|---|
| Shared database and schema | Simple to run and migrate | Schema or database per tenant | One missed filter could leak data, so isolation is tested |
| JWT with bcrypt | No session store needed | Server sessions | Harder to revoke |
| Handler, service, repository | One place for each concern | Database calls in handlers | More files |
| Globally unique email | One sign-in page without an organization field | Unique per organization | A person cannot reuse an email across organizations |
| Files on disk, details in database | Simple for this scale | Object storage | Ties uploads to one server |
| Best-effort audit and notifications | A logging failure does not block work | Same transaction | An entry can be missed |

Full notes are in the [decision log](docs/DECISIONS.md).

## Software development life cycle
The project followed an **iterative and incremental** model: each iteration added a working slice, committed with a Conventional Commit message.

```mermaid
flowchart LR
  A[Requirements] --> B[Design] --> C[Build] --> D[Test] --> E[Deploy] --> F[Maintain]
  F -. next iteration .-> A
```

| Stage | Work done | Output |
|---|---|---|
| Requirements | Identified four roles, tenant isolation and the mandatory stack | Features and Roles sections |
| Design | Chose the layers, tenancy model and data model | [Decision log](docs/DECISIONS.md), [ER diagram](docs/ER_DIAGRAM.md) |
| Build | Backend first, then the Angular application | Source code and commit history |
| Test | API, isolation and unit tests, then automated in CI | Testing section |
| Deploy | Containerised for local deployment | Dockerfiles, Compose file, CI workflow |
| Maintain | Recorded known gaps for later iterations | Scaling path and remaining risks |

### Iterations (December 2026)
| Date | Iteration | Delivered |
|---|---|---|
| 18 | Setup | Repository, API skeleton, PostgreSQL, configuration |
| 19 | Core backend | Schema, sign-in, roles, tenants, people, projects, tasks, comments, notifications, audit log |
| 21 | Files and figures | Attachments, dashboard statistics, landing page polish |
| 22 | Frontend and delivery | Angular screens, theme, Docker, CI, edit and delete, security headers, documentation |

## Database
PostgreSQL 16, accessed through the **Ent** ORM. Main columns are shown.

```mermaid
erDiagram
  TENANT ||--o{ USER : has
  TENANT ||--o{ PROJECT : owns
  TENANT ||--o{ PROJECT_MEMBER : owns
  TENANT ||--o{ TASK : owns
  TENANT ||--o{ COMMENT : owns
  TENANT ||--o{ ATTACHMENT : owns
  TENANT ||--o{ NOTIFICATION : owns
  USER ||--o{ PROJECT : manages
  USER ||--o{ PROJECT_MEMBER : joins
  USER ||--o{ TASK : "is assigned"
  USER ||--o{ TASK : creates
  USER ||--o{ COMMENT : writes
  USER ||--o{ ATTACHMENT : uploads
  USER ||--o{ NOTIFICATION : receives
  PROJECT ||--o{ PROJECT_MEMBER : has
  PROJECT ||--o{ TASK : contains
  TASK ||--o{ COMMENT : has
  TASK ||--o{ ATTACHMENT : has
  TENANT {
    int id PK
    string name UK
    string code UK
    string contact_name
    string contact_email
    string status
  }
  USER {
    int id PK
    int tenant_id FK
    string name
    string email UK
    string password_hash
    string role
    bool is_active
  }
  PROJECT {
    int id PK
    int tenant_id FK
    int manager_id FK
    string name
    string status
    string priority
    datetime start_date
    datetime end_date
  }
  PROJECT_MEMBER {
    int id PK
    int tenant_id FK
    int project_id FK
    int user_id FK
  }
  TASK {
    int id PK
    int tenant_id FK
    int project_id FK
    int assignee_id FK
    int creator_id FK
    string title
    string status
    string priority
    datetime due_date
  }
  COMMENT {
    int id PK
    int tenant_id FK
    int task_id FK
    int author_id FK
    string body
  }
  ATTACHMENT {
    int id PK
    int tenant_id FK
    int task_id FK
    int uploaded_by_id FK
    string original_name
    string stored_name UK
    int size_bytes
  }
  NOTIFICATION {
    int id PK
    int tenant_id FK
    int user_id FK
    string type
    string message
    bool is_read
  }
  AUDIT_LOG {
    int id PK
    int tenant_id
    int actor_id
    string action
    string entity_type
    int entity_id
  }
```

| Table | Stores |
|---|---|
| tenants | Organizations |
| users | Accounts, roles and password hashes |
| projects, project_members | Projects and their teams |
| tasks | Work items with status, priority and due date |
| comments, attachments | Discussion and file details for tasks |
| notifications | In-app alerts |
| audit_logs | History of who did what |

- **Tenant isolation:** tenant-owned tables carry a `tenant_id` that queries filter on. Super Admin users have none.
- **Audit history:** `audit_logs` has no foreign keys, so entries survive deletions.
- **Indexes:** tasks are indexed by tenant with status, assignee and due date.
- **Schema creation:** Ent creates and updates tables at startup outside production. Versioned migrations are future work.

## Screenshots

### Application screens

#### Landing page
![Landing page](docs/screenshots/E00_landing_top.png)

#### Landing page: features and roles (scrolled)
![Landing page: features and roles (scrolled)](docs/screenshots/E00_landing_features.png)

#### Sign-in page
![Sign-in page](docs/screenshots/E01_login.png)

#### Organization dashboard
![Organization dashboard](docs/screenshots/E02_dashboard.png)

#### Project task board
![Project task board](docs/screenshots/E03_task_board.png)

#### People management
![People management](docs/screenshots/E04_people.png)

### Responsive design (mobile and tablet)

#### Mobile: dashboard
![Mobile: dashboard](docs/screenshots/R02_mobile_dashboard.png)

### Test results

#### Backend tests
![Backend tests](docs/screenshots/D04_backend_tests.png)

#### Angular unit tests
![Angular unit tests](docs/screenshots/F01_frontend_tests.png)

### API (Postman)

#### Wrong role returns 403
![Wrong role returns 403](docs/screenshots/C09_wrong_role_403.png)

#### Another organization’s record returns 404
![Another organization’s record returns 404](docs/screenshots/C10_tenant_isolation_404.png)

See [all screenshots](docs/SCREENSHOTS.md).

