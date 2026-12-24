// Shape of a page
export interface Page<T> { data: T[]; total: number; }

// Shape of a project
export interface Project { id: number; name: string; description: string; status: string; priority: string; start_date?: string; end_date?: string; manager_id: number; }

// Shape of a task
export interface Task { id: number; project_id: number; title: string; status: string; priority: string; due_date?: string; assignee_id?: number; overdue: boolean; }

// Shape of a member
export interface Member { user_id: number; name: string; }

// Shape of a note
export interface Note { id: number; message: string; is_read: boolean; }
