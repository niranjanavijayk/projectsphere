# ProjectSphere: Software Requirements Specification

## 1. Introduction
This document states the requirements of ProjectSphere, a web platform where several organizations manage their projects, tasks, files and people. Each organization's data is kept private from the others. It is meant for developers, assessors and maintainers.

## 2. Scope
In scope: sign-in, organization management, people, projects and members, a task board, comments, file attachments, in-app notifications, dashboards and an audit log.

Not in the current version: platform settings, self-service password reset or change, email notifications, versioned database migrations and server-side rendering.

## 3. User roles and permissions
| Role | Permissions |
|---|---|
| Super Admin | Create, activate and deactivate organizations; view platform totals and activity. No access to organization business data. |
| Organization Admin | Manage people, company profile, projects and tasks; read the audit log. |
| Project Manager | Create projects; manage own projects, their members and tasks; view people. |
| Team Member | View assigned work, change status of own tasks, comment and upload files. |

## 4. Functional requirements
| ID | Requirement |
|---|---|
| FR-01 | Users sign in with email and password and see navigation for their role. |
| FR-02 | Inactive users and users of inactive organizations cannot use the system. |
| FR-03 | The Super Admin creates an organization together with its first Organization Admin. |
| FR-04 | The Super Admin lists, searches, activates and deactivates organizations. |
| FR-05 | The Organization Admin adds people, changes names and roles, and activates or deactivates them. Admins cannot deactivate themselves or change their own role. |
| FR-06 | The Organization Admin views and edits the company profile. |
| FR-07 | Admins and Project Managers create projects with a priority and optional dates. The end date cannot be before the start date. |
| FR-08 | Only the project's manager or an Organization Admin edits or deletes a project and manages its members. |
| FR-09 | Tasks have a title, priority, status (to do, in progress, in review, done), due date and assignee. The assignee must be an active project member. |
| FR-10 | Users who can see a task can comment on it and attach files of allowed types up to 10 MB. |
| FR-11 | Users receive in-app notifications about their work and can mark them read. |
| FR-12 | Dashboards show counts limited to what the user may see. |
| FR-13 | Important actions are recorded in an audit log that the Organization Admin can read. |
| FR-14 | Lists support search, sorting, filtering and paging. |
| FR-16 | An Organization Admin resets passwords of managers and members; the Super Admin resets Organization Admins. Project names are unique within an organization. |
| FR-15 | Forms mark required fields and explain invalid input; new passwords are entered twice. |

## 5. Non-functional requirements
| Area | Requirement |
|---|---|
| Tenant isolation | The organization is taken only from the verified token. Another organization's record returns 404. |
| Authentication | Passwords are stored as bcrypt hashes. Tokens are signed (HS256) and expire after 24 hours. |
| Abuse protection | Sign-in is blocked after 10 failures per minute from one address. |
| Upload safety | Allowed file types only, HTML refused, random stored names, served as downloads. |
| Performance | Server-side paging, tenant-first database indexes, at most 25 database connections. |
| Usability | Light and dark themes; show/hide control on password fields. |
| Maintainability | Handler, service and repository layers; automated tests in CI. |

## 6. System requirements
- To run: Docker Desktop with Docker Compose, and a modern web browser.
- To develop: Go 1.27, Node.js with npm, PostgreSQL 16 (or the Compose database).

## 7. Technology stack
| Layer | Technology |
|---|---|
| Frontend | Angular 22, TypeScript, SCSS |
| Backend | Go, Gin, Ent |
| Database | PostgreSQL 16 |
| Deployment | Docker Compose with nginx |
| Testing | Go test, Vitest, Playwright, Postman |
| CI | GitHub Actions |

## 8. Database requirements
One shared PostgreSQL database and schema. Main entities: Tenant, User, Project, ProjectMember, Task, Comment, Attachment, Notification and AuditLog. Tenant-owned rows carry an unchangeable tenant ID. Email addresses are unique across the platform because sign-in has no organization field. Uploaded files are stored on a disk volume; their details are stored in the database. See the [ER diagram](ER_DIAGRAM.md).

## 9. API requirements
A JSON REST API with bearer-token authentication. Errors return a code and a message. Lists accept `page`, `page_size`, `q`, `sort`, `order` and filters.

| Area | Routes |
|---|---|
| Sign-in | `/auth/login`, `/auth/me`, `/auth/logout` |
| Platform | `/admin/tenants`, `/admin/dashboard`, `/admin/activity` |
| Organization and people | `/organization`, `/users` |
| Work | `/projects`, `/tasks`, `/my/tasks`, `/comments`, `/attachments` |
| Other | `/dashboard`, `/notifications`, `/audit-logs`, `/health` |

## 10. Assumptions and constraints
- Each user belongs to one organization; the Super Admin belongs to none.
- The system runs as a single API instance: the sign-in limit is held in memory and files are on a local volume.
- Tables are created automatically outside production; versioned migrations are not yet implemented.
- Signing out does not revoke an issued token before it expires.
- Stronger new-password rules are enforced in the browser; the server requires 8 to 72 characters.
