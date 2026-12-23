import { DataService } from '../../core/services/data.service';
import { ChangeDetectionStrategy } from '@angular/core';
import { DecimalPipe } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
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
      <article>
        <div class="meta">
          <strong>{{ c.author_name }}</strong> <small>{{ c.created_at | timeAgo }}</small>
          <button type="button" class="link" aria-label="Delete comment" (click)="remove('comments', c.id)">Delete</button>
        </div>
        <p>{{ c.body }}</p>
      </article>
    } @empty { <p class="empty">No comments yet.</p> }
    <div class="line">
      <input #text aria-label="New comment" placeholder="Write a comment" maxlength="5000" (keydown.enter)="send(text)" />
      <button type="button" (click)="send(text)">Post</button>
    </div>

    <h3>Files</h3>
    @for (a of files(); track a.id) {
      <article class="file">
        <div>
          <button type="button" class="link name" (click)="download(a)">{{ a.original_name }}</button>
          <small>{{ a.size_bytes < 1024 ? 'Under 1' : (a.size_bytes / 1024 | number: '1.0-0') }} KB · {{ a.uploaded_by_name }}</small>
        </div>
        <button type="button" class="link" aria-label="Delete file" (click)="remove('attachments', a.id)">Delete</button>
      </article>
    } @empty { <p class="empty">No files yet.</p> }
    <input type="file" aria-label="Upload a file (10 MB maximum)" (change)="upload($any($event.target))" />
  `,
})
export class TaskDetail implements OnInit {
  private data = inject(DataService);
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
    this.data.taskItems<Comment>(this.taskId(), 'comments')
      .subscribe({ next: (r) => this.comments.set(r.data), error: this.fail });
  }
  loadFiles() {
    this.data.taskItems<Attachment>(this.taskId(), 'attachments')
      .subscribe({ next: (r) => this.files.set(r.data), error: this.fail });
  }
  send(field: HTMLInputElement) {
    const body = field.value.trim();
    if (!body) return;
    this.error.set('');
    this.data.addTaskItem(this.taskId(), 'comments', { body })
      .subscribe({ next: () => { field.value = ''; this.loadComments(); }, error: this.fail });
  }
  upload(field: HTMLInputElement) {
    const file = field.files?.[0];
    if (!file) return;
    this.error.set('');
    if (file.size > 10 * 1024 * 1024) {
      field.value = '';
      return this.error.set('That file is larger than 10 MB. Choose a smaller one.');
    }
    const data = new FormData();
    data.append('file', file);
    this.data.addTaskItem(this.taskId(), 'attachments', data)
      .subscribe({ next: () => { field.value = ''; this.loadFiles(); }, error: this.fail });
  }
  remove(kind: 'comments' | 'attachments', id: number) {
    if (!confirm('Delete this permanently?')) return;
    this.error.set('');
    this.data.removeItem(kind, id)
      .subscribe({ next: () => (kind === 'comments' ? this.loadComments() : this.loadFiles()), error: this.fail });
  }
  // Downloaded through the service so the interceptor can add the token.
  download(a: Attachment) {
    this.data.download(a.id).subscribe({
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
