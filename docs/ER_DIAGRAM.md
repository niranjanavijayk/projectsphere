# ER Diagram

```mermaid
erDiagram
    TENANT ||--o{ USER : "has (super admin has none)"
    TENANT ||--o{ PROJECT : owns
    TENANT ||--o{ TASK : owns
    TENANT ||--o{ COMMENT : owns
    TENANT ||--o{ ATTACHMENT : owns
    TENANT ||--o{ NOTIFICATION : owns
    TENANT ||--o{ PROJECT_MEMBER : owns
    USER ||--o{ PROJECT : manages
    PROJECT ||--o{ PROJECT_MEMBER : has
    USER ||--o{ PROJECT_MEMBER : "is member"
    PROJECT ||--o{ TASK : contains
    USER ||--o{ TASK : "assigned to"
    USER ||--o{ TASK : creates
    TASK ||--o{ COMMENT : has
    TASK ||--o{ ATTACHMENT : has
    USER ||--o{ COMMENT : writes
    USER ||--o{ NOTIFICATION : receives
    AUDIT_LOG }o--o| TENANT : "tenant_id (no FK)"

    TENANT { int id PK string name UK string code UK string contact_email enum status }
    USER { int id PK int tenant_id FK "nullable" string email UK string password_hash enum role bool is_active }
    PROJECT { int id PK int tenant_id FK string name enum status enum priority int manager_id FK }
    PROJECT_MEMBER { int id PK int tenant_id FK int project_id FK int user_id FK }
    TASK { int id PK int tenant_id FK int project_id FK int assignee_id FK string title enum status enum priority date due_date }
    COMMENT { int id PK int tenant_id FK int task_id FK int author_id FK text body }
    ATTACHMENT { int id PK int tenant_id FK int task_id FK string stored_name UK int size_bytes }
    NOTIFICATION { int id PK int tenant_id FK int user_id FK string message bool is_read }
    AUDIT_LOG { int id PK int tenant_id "nullable" int actor_id string action string entity_type }
```

Design notes
- Every tenant-owned table carries `tenant_id` (immutable). Repositories always filter on it.
- Email is unique platform-wide because there is one login page without a tenant picker.
- Super admin: `user.tenant_id IS NULL`.
- Audit log keeps plain ids (no foreign keys) so history survives deletes.

## Database indexes

Every tenant-owned table has a `tenant_id` column. The tasks table has composite indexes
that start with `tenant_id`, so tenant-scoped queries stay fast:

- `task_tenant_id_status` (tenant_id, status)
- `task_tenant_id_assignee_id` (tenant_id, assignee_id)
- `task_tenant_id_due_date` (tenant_id, due_date)

![Indexes on tasks](screenshots/B04_indexes.png)

The query plan below shows the status index being used for
`WHERE tenant_id = 1 AND status = 'todo'`.

![EXPLAIN ANALYZE](screenshots/B05_explain_analyze.png)

Note: the demo database has only a few rows, so PostgreSQL would normally choose a
sequential scan, which is cheaper for tiny tables. For this screenshot I ran
`SET enable_seqscan = off` to show that the index can serve the query.
With realistic data volumes, the planner picks the index on its own.
