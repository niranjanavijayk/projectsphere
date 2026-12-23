# ProjectSphere: Software Development Life Cycle

## 1. Development methodology
ProjectSphere was built with an iterative and incremental model: each iteration added a working slice and was committed with a Conventional Commit message.

| Date (December 2026) | Iteration | Delivered |
|---|---|---|
| 18 | Setup | Repository, API skeleton, PostgreSQL, configuration |
| 19 | Core backend | Schema, sign-in, roles, organizations, people, projects, tasks, comments, notifications, audit log |
| 21 | Files and figures | Attachments, dashboard statistics, landing page |
| 22 | Frontend and delivery | Angular screens, theme, Docker, CI, security headers, documentation |
| 23 | Refinement and documentation | Admin password reset, unique project names, task popup tidying, initial migration file, SRS and README updates, screenshots, repository cleanup |

## 2. Requirement analysis
Analysis identified four roles (Super Admin, Organization Admin, Project Manager, Team Member), strict separation between organizations, and the required stack of Angular, Go and PostgreSQL. Detailed requirements are in the [SRS](SRS.md).

## 3. System design
The Angular application is served by nginx, which forwards API calls to a Go service. A request passes through middleware (token and role checks), a handler (input and output), a service (business rules and permissions) and a repository (tenant-scoped queries through Ent) to PostgreSQL.

| Decision | Reason | Trade-off |
|---|---|---|
| Shared database and schema | Simple to run | A missed filter could leak data, so isolation is tested |
| JWT with bcrypt | No session store | Tokens are hard to revoke |
| Layered backend | One place for each concern | More files |
| Files on disk | Simple at this scale | Ties uploads to one server |

## 4. Database design
A tenant owns users, projects, tasks, comments, attachments and notifications. A project has a manager, members and tasks; a task has an assignee, a creator, comments and attachments. Audit rows keep plain IDs so history survives deletions. Composite indexes on tasks begin with `tenant_id`, matching how they are filtered.

## 5. Implementation
The backend was built first, then the Angular application with lazy-loaded routes, route guards, an HTTP interceptor for the token and signals for local state. Later refinements moved API calls into Angular services and added form validation, password confirmation and show/hide controls.

## 6. Testing
| Level | Coverage | How it is run |
|---|---|---|
| Backend | Passwords, tokens, configuration, roles, tenant isolation, attachments, dashboards | `go test ./... -p 1 -count=1` |
| Frontend unit | Authentication, pipes, shared behaviour, password and field rules | `npm test -- --watch=false` |
| End to end | Organization Admin signs in and creates a project | `npm run e2e` |
| API | All routes, including error cases | [Postman collection](ProjectSphere.postman_collection.json) |

Known gaps: several Angular components and services lack their own spec files, there is one end-to-end scenario and no load testing.

## 7. Deployment
Docker Compose runs three containers (database, API and nginx web server), with volumes for database data and uploads.

1. Copy `.env.example` to `.env` and set the database password, JWT secret and Super Admin password.
2. Run `docker compose up --build -d`.
3. Run `docker compose exec api ./seed` to create the Super Admin.
4. Open http://localhost:4300.

## 8. Maintenance
Planned improvements: versioned migrations, reusable table and dialog components, platform settings, shorter token lifetime with refresh tokens, object storage for files and a shared store for the sign-in limit.

Server-side rendering is not planned: the screens behind sign-in are private and gain no search-engine benefit, while rendering them on a server would complicate token handling.

## 9. Development workflow and project lifecycle
1. Pick one small task.
2. Inspect the existing code.
3. Make the change and run the tests.
4. Commit and push; GitHub Actions runs checks, tests, the Angular build and Docker image builds.
5. Record remaining issues for the next iteration.

The lifecycle repeats: requirements, design, build, test, deploy, maintain.
