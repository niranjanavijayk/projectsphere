# ProjectSphere features

## Public pages
- Landing page with product features and the four roles.
- Sign-in page that suggests up to five recently used emails (passwords are never stored).

## Application
- Four roles: Super Admin, Organization Admin, Project Manager, Team Member.
- Organization management, people, projects, members and task board.
- Task comments, file attachments and in-app notifications.
- Dashboards, audit log, search, sorting and paging.
- Light and dark themes.

## Forms
- Show and hide password, confirm password, and field validation messages.
- Date checks on projects and tasks, and a file size limit on uploads.

## Security
- Passwords stored as bcrypt hashes; JWT sign-in.
- Role checks and tenant isolation enforced by the server.
- Admin password reset: Organization Admin resets managers and members; Super Admin resets Organization Admins.
- Sign-in is blocked for a minute after 10 failed attempts from one address.
- Security response headers, request size limit and upload file type checks.

## Quality and delivery
- Go tests (including tenant isolation), Angular unit tests and a Playwright end-to-end test.
- Docker Compose and a GitHub Actions pipeline.

## Known limitations
- No self-service "forgot password" by email.
- A temporary password does not have to be changed at next sign-in.
- Existing sessions stay valid after a reset, until they expire.
