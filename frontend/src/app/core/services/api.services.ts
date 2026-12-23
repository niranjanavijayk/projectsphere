import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Page, Project, Task } from '../api.models';
import { User } from '../auth.models';

export type Query = Record<string, string | number>;
export interface Tenant { id: number; name: string; code: string; status: string; }

@Injectable({ providedIn: 'root' })
export class UserService {
  private http = inject(HttpClient);
  list(params: Query) { return this.http.get<Page<User>>('/api/users', { params }); }
  create(body: object) { return this.http.post('/api/users', body); }
  update(id: number, body: object) { return this.http.patch(`/api/users/${id}`, body); }
}

@Injectable({ providedIn: 'root' })
export class TenantService {
  private http = inject(HttpClient);
  list(params: Query) { return this.http.get<Page<Tenant>>('/api/admin/tenants', { params }); }
  create(body: object) { return this.http.post('/api/admin/tenants', body); }
  setActive(id: number, active: boolean) { return this.http.patch(`/api/admin/tenants/${id}/status`, { active }); }
  supportStatus(id: number) {
    return this.http.get<{ active: boolean; expires_at?: string; reason?: string; revoked: boolean }>(`/api/admin/tenants/${id}/support-access`);
  }
  supportView(id: number) {
    return this.http.get<{ tenant: Tenant; user_count: number; project_count: number; task_count: number }>(`/api/admin/tenants/${id}/support-view`);
  }
}

@Injectable({ providedIn: 'root' })
export class ProjectService {
  private http = inject(HttpClient);
  list(params: Query) { return this.http.get<Page<Project>>('/api/projects', { params }); }
  create(body: object) { return this.http.post('/api/projects', body); }
  update(id: number, body: object) { return this.http.patch(`/api/projects/${id}`, body); }
  delete(id: number) { return this.http.delete(`/api/projects/${id}`); }
}

@Injectable({ providedIn: 'root' })
export class TaskService {
  private http = inject(HttpClient);
  list(projectId: string | null, params: Query) {
    return this.http.get<Page<Task>>(projectId ? `/api/projects/${projectId}/tasks` : '/api/tasks', { params });
  }
  create(projectId: string, body: object) { return this.http.post(`/api/projects/${projectId}/tasks`, body); }
  update(id: number, body: object) { return this.http.patch(`/api/tasks/${id}`, body); }
  delete(id: number) { return this.http.delete(`/api/tasks/${id}`); }
}
