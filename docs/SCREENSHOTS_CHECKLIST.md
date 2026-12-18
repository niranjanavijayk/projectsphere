# Screenshot Checklist

**Rules**
- Windows: press `Win + Shift + S`, select the area, then paste into Paint or save it. Save as PNG in `docs/screenshots/`.
- Name files exactly like below so the README can link them. Take each one the moment the feature works, not at the end.
- Browser window about 1280 px wide. Hide personal info (real email, tokens, passwords). Demo passwords are fine.
- Tick the box when done.


## How screenshots are used (3 places)
1. `docs/screenshots/` + `docs/SCREENSHOTS.md`: ALL screenshots, grouped by module, each with a one-line caption. (Claude builds this file at the end from your image names.)
2. `README.md`: only the KEY screenshots below (marked KEY).
3. PowerPoint: the same KEY screenshots, one per slide with a short caption.

## KEY screenshots (README + PPT as well)
- KEY `A02_github_repo_private.png`   professional repo setup
- KEY `H01_architecture_diagram.png`   how the system fits together
- KEY `B01_er_diagram.png`   database design
- KEY `H03_tenant_isolation_diagram.png`   the main security idea
- KEY `C10_tenant_isolation_404.png`   proof isolation works
- KEY `C09_wrong_role_403.png`   proof roles work
- KEY `D01_go_test_pass.png`   backend tests passing
- KEY `E01_login.png`   login page
- KEY `E04_admin_dashboard.png`   Super Admin view
- KEY `E08_org_dashboard.png`   Organization Admin view
- KEY `E15_task_list_filters.png`   Project Manager view
- KEY `E19_task_detail_comments.png`   Team Member view
- KEY `E28_mobile_375.png`   responsive design
- KEY `G03_ci_pipeline_green.png`   CI/CD working
- KEY `G01_docker_compose_up.png`   one-command run

## A. Setup and process (take as you go)
- [ ] `A01_tool_versions.png`   terminal showing git, go, node, npm, docker, ng versions
- [ ] `A02_github_repo_private.png`   repo page with the lock / Private label
- [ ] `A03_commit_history.png`   GitHub commits page showing meaningful messages (take again at the end)
- [ ] `A04_docker_postgres_running.png`   Docker Desktop or `docker ps` with the db container healthy
- [ ] `A05_health_endpoint.png`   browser at localhost:8080/health

## B. Database
- [ ] `B01_er_diagram.png`   rendered ER diagram
- [ ] `B02_tables_in_db_client.png`   DBeaver/pgAdmin listing all tables
- [ ] `B03_tenant_id_column.png`   one table's columns showing `tenant_id`
- [ ] `B04_indexes.png`   indexes on tasks table
- [ ] `B05_explain_analyze.png`   query plan using an index
- [ ] `B06_migrations_applied.png`   migration output or migration files

## C. Backend API (Postman and Swagger)
- [ ] `C01_swagger_overview.png`   Swagger page with all endpoint groups
- [ ] `C02_swagger_login.png`   login endpoint expanded
- [ ] `C03_postman_collection.png`   collection tree with folders per role
- [ ] `C04_login_super_admin.png`, `C05_login_org_admin.png`, `C06_login_pm.png`, `C07_login_member.png`   each shows JWT response
- [ ] `C08_wrong_password_401.png`
- [ ] `C09_wrong_role_403.png`   e.g. Team Member trying to create a project
- [ ] `C10_tenant_isolation_404.png`   Tenant A token requesting Tenant B's project id
- [ ] `C11_validation_error_400.png`   bad body with clear error message
- [ ] `C12_pagination_search.png`   list with page, total, filter params
- [ ] `C13_file_upload_download.png`
- [ ] `C14_rate_limit_429.png`   login brute-force blocked
- [ ] `C15_security_headers.png`   response headers in Postman or browser DevTools

## D. Backend tests
- [ ] `D01_go_test_pass.png`   `go test ./... -race -cover` all green
- [ ] `D02_coverage_report.png`   coverage per package (or HTML report)
- [ ] `D03_isolation_tests_pass.png`   the tenant-isolation and RBAC tests running verbose

## E. Frontend, per role (each screen in normal state)
Login
- [ ] `E01_login.png`, `E02_login_validation_errors.png`, `E03_login_wrong_password.png`
Super Admin
- [ ] `E04_admin_dashboard.png`, `E05_tenant_list.png`, `E06_create_tenant_dialog.png`, `E07_tenant_deactivated.png`
Organization Admin
- [ ] `E08_org_dashboard.png`, `E09_users_list.png`, `E10_create_user_form.png`, `E11_company_profile.png`, `E12_audit_log.png`
Project Manager
- [ ] `E13_projects_list.png`, `E14_project_detail_members.png`, `E15_task_list_filters.png`, `E16_create_task_form.png`, `E17_assign_task.png`
Team Member
- [ ] `E18_my_tasks.png`, `E19_task_detail_comments.png`, `E20_upload_attachment.png`, `E21_status_update.png`
Shared
- [ ] `E22_notifications_dropdown.png`, `E23_dashboard_overdue.png`
UI states
- [ ] `E24_loading_state.png`, `E25_empty_state.png`, `E26_error_state_toast.png`, `E27_success_toast.png`
Responsive
- [ ] `E28_mobile_375.png`, `E29_tablet_768.png`
Access control (frontend)
- [ ] `E30_role_based_menu_differences.png`   side-by-side: same sidebar for two roles
- [ ] `E31_unauthorized_redirect.png`   member opening an admin URL

## F. Frontend quality
- [ ] `F01_ng_test_pass.png`   unit/spec tests green
- [ ] `F02_e2e_pass.png`   Playwright report
- [ ] `F03_lighthouse.png`   performance / accessibility scores
- [ ] `F04_build_bundle_lazy_chunks.png`   `ng build` output showing lazy chunks

## G. DevOps
- [ ] `G01_docker_compose_up.png`   all containers running
- [ ] `G02_docker_desktop_containers.png`
- [ ] `G03_ci_pipeline_green.png`   GitHub Actions successful run
- [ ] `G04_ci_jobs_detail.png`   backend and frontend job steps

## H. Extras for the presentation
- [ ] `H01_architecture_diagram.png`, `H02_auth_sequence_diagram.png`, `H03_tenant_isolation_diagram.png`