# Decision Log (Architecture Decision Records)

How to use: when you make a choice, fill the **Status** and **Notes** lines. Keep it honest.
If you change your mind, don't delete, add "Superseded by D-xx". Interviewers love this.

Format: Context -> Decision -> Why -> Alternatives -> Trade-offs / what I'd improve.

---
## D-01  Project structure: layered architecture
- **Context:** Spec requires handlers, services, repositories, DTOs, middleware.
- **Decision:** `handler` (HTTP only) -> `service` (business rules) -> `repository` (Ent queries). DTOs separate from Ent models.
- **Why:** Each layer has one job, so services are testable without HTTP, and DB code is in one place where tenant filtering is enforced.
- **Alternatives:** Handlers calling Ent directly (faster to write, but tenant checks get scattered and forgotten).
- **Trade-off:** More files/boilerplate. **Improve:** interfaces for repositories so services can be unit-tested with mocks.
- **Status:** [ ] decided  **Notes:**

## D-02  Auth: JWT + bcrypt
- **Decision:** Login returns a signed JWT (HS256) with `user_id`, `role`, `tenant_id`, `exp`. Passwords hashed with bcrypt.
- **Why:** Stateless, simple to verify in Gin middleware, Angular interceptor attaches it. bcrypt is slow on purpose, so brute force is costly.
- **Alternatives:** Server sessions (need a store); Argon2id (arguably stronger, bcrypt is simpler and standard); RS256 (better if many services verify tokens).
- **Trade-off:** JWT can't be revoked before expiry. **Mitigation/improve:** short expiry (e.g. 15-60 min) + refresh token; check user `is_active` on each request.
- **Status:** [ ] decided  **Notes:**

## D-03  Multi-tenant isolation (THE most important decision)
- **Context:** One database, many organizations. A leak between tenants is the worst possible bug.
- **Decision:** Shared database, shared schema, `tenant_id` column on every tenant-owned table. `tenant_id` is read **only from the verified JWT** into request context, never from body, query, header or URL.
  Every repository method takes `tenantID` and filters on it. Fetch-by-id always uses `id AND tenant_id`.
- **Why:** Simplest to run and migrate; scales fine for this scope. Cross-tenant ID guessing returns 404, not data.
- **Alternatives:** Schema-per-tenant or DB-per-tenant (stronger isolation, much more operational cost); Postgres RLS (great defence in depth, more setup).
- **Trade-off:** Isolation depends on code discipline. **Mitigation:** one place to scope queries, plus isolation tests. **Improve:** RLS as a second safety net.
- **Status:** [ ] decided  **Notes:**

## D-04  Super Admin vs tenant data
- **Decision:** Super Admin has `tenant_id = NULL` and can only call `/admin/*` endpoints (tenants, platform stats). No access to tenant business tables.
- **Why:** Spec says support access must be *explicitly authorized*, so default is no access.
- **Improve:** a time-limited, audited "support grant" the Org Admin can enable.
- **Status:** [x] decided  **Notes:** Org Admins grant or revoke temporary access (up to 24 hours). Super Admin support view is read-only and requires an active, unexpired grant; grant, revoke and view actions are audited.

## D-05  RBAC model
- **Decision:** Fixed roles: super_admin, org_admin, project_manager, team_member. Gin middleware `RequireRole(...)` per route group, plus resource checks in services (e.g. team member can only update status of **their own** task; PM only manages projects they manage).
- **Why:** Route-level check is coarse; ownership check is the part people forget.
- **Alternatives:** Permission tables (flexible, overkill here).
- **Status:** [ ] decided  **Notes:**

## D-06  ORM and migrations: Ent + PostgreSQL
- **Decision:** Ent schemas with edges, indexes on `(tenant_id, ...)`, unique constraints scoped per tenant (e.g. unique email per tenant, or globally; decide and note it). Versioned migrations for submission, auto-migrate in dev.
- **Why:** Ent is typed, generates code, relationships are explicit. Compound indexes with `tenant_id` first match how queries filter.
- **Status:** [ ] decided  **Notes:**
- **Question to settle:** is email unique globally or per tenant? (Same-panel login is simpler if globally unique. Write down what you chose and why.)

## D-07  File uploads
- **Decision:** Store files on disk (Docker volume), metadata in DB (`tenant_id`, `task_id`, original name, stored name, size, mime). Stored name is a random UUID. Download endpoint checks tenant + task access before streaming.
- **Why:** Simple; never serve the upload folder statically (that would bypass auth).
- **Safety:** size limit, extension/MIME allow-list, sanitize filenames.
- **Improve:** S3/MinIO with signed URLs.
- **Status:** [ ] decided  **Notes:**

## D-08  Audit logs and notifications
- **Decision:** Service layer writes an audit row (actor, action, entity, entity_id, tenant_id, time) on create/update/delete. Notifications created on task assignment and status change.
- **Why:** Doing it in services (not handlers) means it can't be skipped by adding a new route.
- **Use a transaction** when a change and its audit row must succeed or fail together.
- **Status:** [ ] decided  **Notes:**

## D-09  Frontend architecture
- **Decision:** Angular standalone components, feature folders (`auth`, `admin`, `dashboard`, `projects`, `tasks`, ...), lazy-loaded routes, `authGuard` + `roleGuard`, HTTP interceptor for JWT + 401 handling, signals for local state, RxJS for HTTP.
- **Why:** Matches spec; lazy loading keeps the admin bundle away from tenant users.
- **Reminder to self:** frontend guards are for UX only. Real security is the backend.
- **Status:** [ ] decided  **Notes:**

## D-10  Pagination, search, sort
- **Decision:** Server-side, `?page=&page_size=&q=&sort=&order=&status=`. Whitelist sortable columns.
- **Why:** Client-side paging breaks with large data. Whitelisting avoids sorting by arbitrary columns.
- **Status:** [ ] decided  **Notes:**

## D-11  Error handling and validation
- **Decision:** Gin binding validators on DTOs; services return typed errors; one central error middleware maps them to 400/401/403/404/409/422/500 with a consistent JSON body.
- **Why:** Handlers stay thin; clients get predictable errors.
- **Status:** [ ] decided  **Notes:**

## D-12  Testing strategy
- **Decision:** Backend: unit tests for services, integration tests for APIs against a test Postgres, plus **security tests** (cross-tenant access, wrong-role access). Frontend: a few component/form tests. One e2e flow.
- **Status:** [ ] decided  **Notes:**

## Add your own below (copy any block above)
