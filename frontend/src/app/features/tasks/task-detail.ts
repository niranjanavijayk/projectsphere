import { ChangeDetectionStrategy } from '@angular/core';
import { DecimalPipe } from '@angular/common';
import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { Component, OnInit, inject, input, signal } from '@angular/core';
import { Page } from '../../core/api.models';
import { errorMessage } from '../../core/error-message';
import { TimeAgoPipe } from '../../shared/pipes';

interface Comment { id: number; author_name: string; body: string; created_at: string; }
interface Attachment { id: number; original_name: string; size_bytes: number; uploaded_by_name: string; }

@Component({
  selector: 'app-task-detail',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [DecimalPipe, TimeAgoPipe],
  template: `
    @if (error()) { <p class="error" role="alert">{{ error() }}</p> }
    <h3>Comments</h3>
    @for (c of comments(); track c.id) {
      <p><strong>{{ c.author_name }}</strong> <small>{{ c.created_at | timeAgo }}</small><br />{{ c.body }}<br /><button type="button" class="ghost" (click)="remove('comments', c.id)">Delete comment</button></p>
    } @empty { <p>No comments yet.</p> }
    <input #text aria-label="New comment" placeholder="Write a comment" maxlength="5000" />
    <button type="button" (click)="send(text)">Post comment</button>

    <h3>Files</h3>
    @for (a of files(); track a.id) {
      <p><button type="button" class="ghost" (click)="download(a)">{{ a.original_name }}</button>
        <small>{{ a.size_bytes / 1024 | number: '1.0-0' }} KB, {{ a.uploaded_by_name }}</small>
        <button type="button" class="ghost" (click)="remove('attachments', a.id)">Delete file</button></p>
    } @empty { <p>No files yet.</p> }
    <input type="file" aria-label="Upload a file (10 MB maximum)" (change)="upload($any($event.target))" />
  `,
})
export class TaskDetail implements OnInit {
  private http = inject(HttpClient);
  taskId = input.required<number>();
  comments = signal<Comment[]>([]);
  files = signal<Attachment[]>([]);
  error = signal('');
  private fail = (e: HttpErrorResponse) => this.error.set(errorMessage(e));
  private url = (kind: string) => `/api/tasks/${this.taskId()}/${kind}`;

  ngOnInit() {
    this.loadComments();
    this.loadFiles();
  }
  loadComments() {
    this.http.get<Page<Comment>>(this.url('comments'), { params: { page_size: 100 } })
      .subscribe({ next: (r) => this.comments.set(r.data), error: this.fail });
  }
  loadFiles() {
    this.http.get<Page<Attachment>>(this.url('attachments'), { params: { page_size: 100 } })
      .subscribe({ next: (r) => this.files.set(r.data), error: this.fail });
  }
  send(field: HTMLInputElement) {
    const body = field.value.trim();
    if (!body) return;
    this.error.set('');
    this.http.post(this.url('comments'), { body })
      .subscribe({ next: () => { field.value = ''; this.loadComments(); }, error: this.fail });
  }
  upload(field: HTMLInputElement) {
    const file = field.files?.[0];
    if (!file) return;
    this.error.set('');
    const data = new FormData();
    data.append('file', file);
    this.http.post(this.url('attachments'), data)
      .subscribe({ next: () => { field.value = ''; this.loadFiles(); }, error: this.fail });
  }
  remove(kind: 'comments' | 'attachments', id: number) {
    if (!confirm('Delete this permanently?')) return;
    this.error.set('');
    this.http.delete(`/api/${kind}/${id}`)
      .subscribe({ next: () => (kind === 'comments' ? this.loadComments() : this.loadFiles()), error: this.fail });
  }
  // Downloaded through HttpClient so the interceptor can add the token.
  download(a: Attachment) {
    this.http.get(`/api/attachments/${a.id}/download`, { responseType: 'blob' }).subscribe({
      next: (blob) => {
        const link = document.createElement('a');
        link.href = URL.createObjectURL(blob);
        link.download = a.original_name;
        link.click();
        URL.revokeObjectURL(link.href);
      },
      error: this.fail,
    });
  }
}
