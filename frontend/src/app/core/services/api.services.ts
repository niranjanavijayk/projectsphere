// Imports
import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Page, Project, Task } from '../api.models';
import { User } from '../auth.models';

export type Query = Record<string, string | number>;

// Shape of a tenant
export interface Tenant { id: number; name: string; code: string; status: string; }

// A service that the whole app can share
@Injectable({ providedIn: 'root' })

// The user service class
export class UserService {
  // Get a shared service (dependency injection)
  private http = inject(HttpClient);
  // GET a list
  list(params: Query) { return this.http.get<Page<User>>('/api/users', { params }); }
  // Save a new record
  create(body: object) { return this.http.post('/api/users', body); }
  // Send changes
  update(id: number, body: object) { return this.http.patch(`/api/users/${id}`, body); }
}

// A service that the whole app can share
@Injectable({ providedIn: 'root' })

// The tenant service class
export class TenantService {
  // Get a shared service (dependency injection)
  private http = inject(HttpClient);
  // GET a list
  list(params: Query) { return this.http.get<Page<Tenant>>('/api/admin/tenants', { params }); }
  // Save a new record
  create(body: object) { return this.http.post('/api/admin/tenants', body); }
  // Activate or deactivate
  setActive(id: number, active: boolean) { return this.http.patch(`/api/admin/tenants/${id}/status`, { active }); }

  // Support status
  supportStatus(id: number) {
    // Return the result
    return this.http.get<{ active: boolean; expires_at?: string; reason?: string; revoked: boolean }>(`/api/admin/tenants/${id}/support-access`);
  }

  // Support view
  supportView(id: number) {
    // Return the result
    return this.http.get<{ tenant: Tenant; user_count: number; project_count: number; task_count: number }>(`/api/admin/tenants/${id}/support-view`);
  }
}

// A service that the whole app can share
@Injectable({ providedIn: 'root' })

// The project service class
export class ProjectService {
  // Get a shared service (dependency injection)
  private http = inject(HttpClient);
  // GET a list
  list(params: Query) { return this.http.get<Page<Project>>('/api/projects', { params }); }
  // Save a new record
  create(body: object) { return this.http.post('/api/projects', body); }
  // Send changes
  update(id: number, body: object) { return this.http.patch(`/api/projects/${id}`, body); }
  // DELETE one
  delete(id: number) { return this.http.delete(`/api/projects/${id}`); }
}

// A service that the whole app can share
@Injectable({ providedIn: 'root' })
// All task API calls
export class TaskService {
  // Get a shared service (dependency injection)
  private http = inject(HttpClient);
  // GET a list
  list(projectId: string | null, params: Query) {
    // Return the result
    return this.http.get<Page<Task>>(projectId ? `/api/projects/${projectId}/tasks` : '/api/tasks', { params });
  }
  // Save a new record
  create(projectId: string, body: object) { return this.http.post(`/api/projects/${projectId}/tasks`, body); }
  // Send changes
  update(id: number, body: object) { return this.http.patch(`/api/tasks/${id}`, body); }
  // DELETE one
  delete(id: number) { return this.http.delete(`/api/tasks/${id}`); }
}
