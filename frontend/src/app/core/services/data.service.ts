// Imports
import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Member, Note, Page } from '../api.models';
import { Query } from './api.services';

// A service that the whole app can share
@Injectable({ providedIn: 'root' })

// The data service class
export class DataService {
  // Get a shared service (dependency injection)
  private http = inject(HttpClient);
  people<T>() { return this.http.get<Page<T>>('/api/users', { params: { page_size: 100 } }); }

  // Members: send GET to the API
  members(projectId: string) { return this.http.get<Member[] | Page<Member>>(`/api/projects/${projectId}/members`); }
  // Add a person to the project
  addMember(projectId: string, user_id: number) { return this.http.post(`/api/projects/${projectId}/members`, { user_id }); }
  taskItems<T>(taskId: number, kind: 'comments' | 'attachments') { return this.http.get<Page<T>>(`/api/tasks/${taskId}/${kind}`, { params: { page_size: 100 } }); }

  // Add task item: send POST to the API
  addTaskItem(taskId: number, kind: 'comments' | 'attachments', body: object) { return this.http.post(`/api/tasks/${taskId}/${kind}`, body); }

  // Remove item: send DELETE to the API
  removeItem(kind: string, id: number) { return this.http.delete(`/api/${kind}/${id}`); }

  // Download: send GET to the API
  download(id: number) { return this.http.get(`/api/attachments/${id}/download`, { responseType: 'blob' }); }
  auditLog<T>(params: Query) { return this.http.get<Page<T>>('/api/audit-logs', { params }); }

  // Organization: send GET to the API
  organization() { return this.http.get<Record<string, string>>('/api/organization'); }

  // Save organization: send PATCH to the API
  saveOrganization(body: object) { return this.http.patch('/api/organization', body); }

  // Support access status: send GET to the API
  supportAccessStatus() { return this.http.get<{ active: boolean; expires_at?: string; reason?: string; revoked: boolean }>('/api/organization/support-access'); }

  // Grant support access
  grantSupportAccess(expires_in_minutes: number, reason: string) {
    // Return the result
    return this.http.post('/api/organization/support-access', { expires_in_minutes, reason });
  }

  // Revoke support access: send POST to the API
  revokeSupportAccess() { return this.http.post('/api/organization/support-access/revoke', {}); }
  dashboard<T>(url: string) { return this.http.get<T>(url); }
  // Sign out
  logout() { return this.http.post('/api/auth/logout', {}); }

  // Unread count: send GET to the API
  unreadCount() { return this.http.get<{ unread: number }>('/api/notifications/unread-count'); }

  // Notifications: send GET to the API
  notifications() { return this.http.get<Page<Note>>('/api/notifications'); }
  // Mark notifications as read
  readAll() { return this.http.post('/api/notifications/read-all', {}); }
}
