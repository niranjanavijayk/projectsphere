import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Member, Note, Page } from '../api.models';
import { Query } from './api.services';

@Injectable({ providedIn: 'root' })
export class DataService {
  private http = inject(HttpClient);
  people<T>() { return this.http.get<Page<T>>('/api/users', { params: { page_size: 100 } }); }
  members(projectId: string) { return this.http.get<Member[] | Page<Member>>(`/api/projects/${projectId}/members`); }
  addMember(projectId: string, user_id: number) { return this.http.post(`/api/projects/${projectId}/members`, { user_id }); }
  taskItems<T>(taskId: number, kind: 'comments' | 'attachments') { return this.http.get<Page<T>>(`/api/tasks/${taskId}/${kind}`, { params: { page_size: 100 } }); }
  addTaskItem(taskId: number, kind: 'comments' | 'attachments', body: object) { return this.http.post(`/api/tasks/${taskId}/${kind}`, body); }
  removeItem(kind: string, id: number) { return this.http.delete(`/api/${kind}/${id}`); }
  download(id: number) { return this.http.get(`/api/attachments/${id}/download`, { responseType: 'blob' }); }
  auditLog<T>(params: Query) { return this.http.get<Page<T>>('/api/audit-logs', { params }); }
  organization() { return this.http.get<Record<string, string>>('/api/organization'); }
  saveOrganization(body: object) { return this.http.patch('/api/organization', body); }
  supportAccessStatus() { return this.http.get<{ active: boolean; expires_at?: string; reason?: string; revoked: boolean }>('/api/organization/support-access'); }
  grantSupportAccess(expires_in_minutes: number, reason: string) {
    return this.http.post('/api/organization/support-access', { expires_in_minutes, reason });
  }
  revokeSupportAccess() { return this.http.post('/api/organization/support-access/revoke', {}); }
  dashboard<T>(url: string) { return this.http.get<T>(url); }
  logout() { return this.http.post('/api/auth/logout', {}); }
  unreadCount() { return this.http.get<{ unread: number }>('/api/notifications/unread-count'); }
  notifications() { return this.http.get<Page<Note>>('/api/notifications'); }
  readAll() { return this.http.post('/api/notifications/read-all', {}); }
}
