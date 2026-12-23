// Rebuilds the README screenshot section and docs/SCREENSHOTS.md from the images that exist.
// Run from the project root: node screenshots.mjs  (safe to run again after adding images)
import { existsSync, readFileSync, writeFileSync } from 'node:fs';

const KEY = true;
const groups = {
  'Application screens': [
    ['E00_landing_top', 'Landing page', KEY], ['E00_landing_features', 'Landing page: features and roles (scrolled)', KEY],
    ['E01_login', 'Sign-in page', KEY], ['E02_dashboard', 'Organization dashboard', KEY],
    ['E03_task_board', 'Project task board', KEY], ['E04_people', 'People management', KEY],
    ['E05_reset_password', 'Admin password reset', KEY], ['E06_organizations', 'Super Admin: organizations'],
    ['E07_projects', 'Projects list'], ['E08_task_detail', 'Task details with comments and attachments'],
    ['E09_form_validation', 'Form validation messages'], ['E10_dark_mode', 'Dark theme'],
    ['E11_audit_log', 'Audit log page'],
  ],
  'Responsive design (mobile and tablet)': [
    ['R01_mobile_login', 'Mobile: sign-in', KEY], ['R02_mobile_dashboard', 'Mobile: dashboard', KEY],
    ['R03_mobile_task_board', 'Mobile: task board'], ['R04_tablet_dashboard', 'Tablet: dashboard'],
  ],
  'Test results': [
    ['D04_backend_tests', 'Backend tests', KEY], ['F01_frontend_tests', 'Angular unit tests', KEY],
    ['F02_frontend_build', 'Frontend production build'], ['F03_playwright', 'Playwright end-to-end test', KEY],
    ['F04_playwright_report', 'Playwright report'], ['D02_coverage_report', 'Backend coverage report'],
    ['D03_isolation_tests_pass', 'Tenant isolation tests'],
  ],
  'CI pipeline and deployment': [
    ['G01_ci_pipeline', 'GitHub Actions pipeline', KEY], ['G02_ci_backend', 'CI backend job'],
    ['G03_ci_frontend', 'CI frontend job'], ['G04_docker_containers', 'Application containers running'],
    ['A01_tool_versions', 'Development tool versions'], ['A05_health_endpoint', 'API health endpoint'],
  ],
  'API (Postman)': [
    ['H01_postman_collection', 'Postman collection', KEY], ['H02_reset_password_204', 'Password reset returns 204'],
    ['H03_reset_other_tenant_404', 'Reset across organizations returns 404'],
    ['C08_wrong_password_401', 'Wrong password returns 401'], ['C09_wrong_role_403', 'Wrong role returns 403', KEY],
    ['C10_tenant_isolation_404', 'Another organization’s record returns 404', KEY],
    ['C11_validation_error_400', 'Invalid input returns 400'], ['C12_pagination_search', 'Search, sorting and paging'],
    ['C13_upload_attachment', 'File upload'], ['C16_comment_created_201', 'Comment created'],
    ['C17_notifications_list', 'Notifications'], ['C18_audit_log_response', 'Audit log response'],
    ['C19_comments_tenant_isolation_404', 'Comments are isolated by organization'],
    ['C20_dashboard_stats', 'Dashboard figures'], ['C21_platform_dashboard', 'Platform figures'],
  ],
  Database: [
    ['B02_tables_in_db_client', 'Database tables'], ['B03_tenant_id_column', 'tenant_id column'],
    ['B04_indexes', 'Indexes'], ['B05_explain_analyze', 'Query plan'],
  ],
};

const has = ([n]) => existsSync(`docs/screenshots/${n}.png`);
function section(level, list, prefix) {
  return list.filter(has).map(([n, c]) => `${level} ${c}\n![${c}](${prefix}screenshots/${n}.png)\n`).join('\n');
}
let readme = '## Screenshots\n\n';
let detail = '# Screenshots\n\nKey screenshots are in the [README](../README.md).\n\n';
const missing = [];
for (const [title, list] of Object.entries(groups)) {
  const key = list.filter((s) => s[2]);
  if (key.some(has)) readme += `### ${title}\n\n${section('####', key, 'docs/')}\n`;
  if (list.some(has)) detail += `## ${title}\n\n${section('###', list, '')}\n`;
  missing.push(...list.filter((s) => !has(s)).map(([n, c]) => `${n}.png  ${c}`));
}
readme += 'See [all screenshots](docs/SCREENSHOTS.md).\n\n';
const old = readFileSync('README.md', 'utf8');
const text = old.replace(/\r\n/g, '\n');
const start = text.indexOf('## Screenshots\n');
const next = start < 0 ? -1 : text.indexOf('\n## ', start + 1);
const result = start < 0 ? `${text}\n${readme}` : text.slice(0, start) + readme + (next < 0 ? '' : text.slice(next + 1));
writeFileSync('README.md', old.includes('\r\n') ? result.replace(/\n/g, '\r\n') : result);
writeFileSync('docs/SCREENSHOTS.md', detail);
console.log(missing.length ? `Still to capture:\n${missing.join('\n')}` : 'All screenshots are present.');
