export interface Page<T> { data: T[]; total: number; }
export interface Project { id: number; name: string; description: string; status: string; priority: string; start_date?: string; end_date?: string; manager_id: number; }
export interface Task { id: number; project_id: number; title: string; status: string; priority: string; due_date?: string; assignee_id?: number; overdue: boolean; }
export interface Member { user_id: number; name: string; }
export interface Note { id: number; message: string; is_read: boolean; }
