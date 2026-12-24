// Imports
import { DataService } from '../../core/services/data.service';
import { ChangeDetectionStrategy } from '@angular/core';
import { DecimalPipe } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, OnInit, inject, input, signal } from '@angular/core';
import { Page } from '../../core/api.models';
import { errorMessage } from '../../core/error-message';
import { TimeAgoPipe } from '../../shared/pipes';

// Shape of a comment
interface Comment { id: number; author_name: string; body: string; created_at: string; }

// Shape of a attachment
interface Attachment { id: number; original_name: string; size_bytes: number; uploaded_by_name: string; }

// Component settings: tag, imports and HTML
@Component({
  selector: 'app-task-detail',                       // Tag name of this component
  changeDetection: ChangeDetectionStrategy.OnPush,   // Redraw only when needed
  imports: [DecimalPipe, TimeAgoPipe],               // Things the template uses
  template: `
    <!-- Show the error message, if any -->
    @if (error()) { <p class="error" role="alert">{{ error() }}</p> }
    <!-- Heading -->
    <h3>Comments</h3>
    <!-- Repeat for each item -->
    @for (c of comments(); track c.id) {
      <!-- One card -->
      <article>
        <!-- Box that groups things -->
        <div class="meta">
          <!-- Bold text -->
          <strong>{{ c.author_name }}</strong> <small>{{ c.created_at | timeAgo }}</small>
          <!-- Button; (click) runs a function -->
          <button type="button" class="link" aria-label="Delete comment" (click)="remove('comments', c.id)">Delete</button>
        </div>
        <!-- Line of text -->
        <p>{{ c.body }}</p>
      </article>
    } @empty { <p class="empty">No comments yet.</p> }
    <!-- Box that groups things -->
    <div class="line">
      <!-- Input box -->
      <input #text aria-label="New comment" placeholder="Write a comment" maxlength="5000" (keydown.enter)="send(text)" />
      <!-- Button; (click) runs a function -->
      <button type="button" (click)="send(text)">Post</button>
    </div>

    <!-- Heading -->
    <h3>Files</h3>
    <!-- Repeat for each item -->
    @for (a of files(); track a.id) {
      <!-- One card -->
      <article class="file">
        <!-- Box that groups things -->
        <div>
          <!-- Button; (click) runs a function -->
          <button type="button" class="link name" (click)="download(a)">{{ a.original_name }}</button>
          <!-- Small note -->
          <small>{{ a.size_bytes < 1024 ? 'Under 1' : (a.size_bytes / 1024 | number: '1.0-0') }} KB · {{ a.uploaded_by_name }}</small>
        </div>
        <!-- Button; (click) runs a function -->
        <button type="button" class="link" aria-label="Delete file" (click)="remove('attachments', a.id)">Delete</button>
      </article>
    } @empty { <p class="empty">No files yet.</p> }
    <!-- Choose a file to upload -->
    <input type="file" aria-label="Upload a file (10 MB maximum)" (change)="upload($any($event.target))" />
  `,
})

// The task detail class
export class TaskDetail implements OnInit {
  // Get a shared service (dependency injection)
  private data = inject(DataService);
  // Value received from the parent component
  taskId = input.required<number>();
  // Screen value: the view updates when it changes
  comments = signal<Comment[]>([]);
  // Screen value: the view updates when it changes
  files = signal<Attachment[]>([]);
  // Screen value: the view updates when it changes
  error = signal('');
  private fail = (e: HttpErrorResponse) => this.error.set(errorMessage(e));
  private url = (kind: string) => `/api/tasks/${this.taskId()}/${kind}`;

  // Load comments and files when opened
  ngOnInit() {
    // Run load comments
    this.loadComments();

    // Run load files
    this.loadFiles();
  }
  // Get comments
  loadComments() {
    // Call the service: task items
    this.data.taskItems<Comment>(this.taskId(), 'comments')

      // Send the request and wait for the reply
      .subscribe({ next: (r) => this.comments.set(r.data), error: this.fail });
  }
  // Get files
  loadFiles() {
    // Call the service: task items
    this.data.taskItems<Attachment>(this.taskId(), 'attachments')

      // Send the request and wait for the reply
      .subscribe({ next: (r) => this.files.set(r.data), error: this.fail });
  }
  // Post a comment
  send(field: HTMLInputElement) {
    // Keep body
    const body = field.value.trim();

    // Check the condition
    if (!body) return;
    // Clear the old error
    this.error.set('');

    // Call the service: add task item
    this.data.addTaskItem(this.taskId(), 'comments', { body })

      // Send the request and wait for the reply
      .subscribe({ next: () => { field.value = ''; this.loadComments(); }, error: this.fail });
  }
  // Check the size, then upload
  upload(field: HTMLInputElement) {
    // Keep file
    const file = field.files?.[0];

    // Check the condition
    if (!file) return;
    // Clear the old error
    this.error.set('');

    // Check the condition
    if (file.size > 10 * 1024 * 1024) {
      field.value = '';

      // Return the result
      return this.error.set('That file is larger than 10 MB. Choose a smaller one.');
    }

    // Keep data
    const data = new FormData();
    data.append('file', file);

    // Call the service: add task item
    this.data.addTaskItem(this.taskId(), 'attachments', data)

      // Send the request and wait for the reply
      .subscribe({ next: () => { field.value = ''; this.loadFiles(); }, error: this.fail });
  }
  // Delete a record
  remove(kind: 'comments' | 'attachments', id: number) {
    // Ask before deleting
    if (!confirm('Delete this permanently?')) return;
    // Clear the old error
    this.error.set('');

    // Call the service: remove item
    this.data.removeItem(kind, id)

      // Send the request and wait for the reply
      .subscribe({ next: () => (kind === 'comments' ? this.loadComments() : this.loadFiles()), error: this.fail });
  }
  // Downloaded through the service so the interceptor can add the token.
  // Download with the token attached
  download(a: Attachment) {
    // Call the API; subscribe starts the request
    this.data.download(a.id).subscribe({
      // When it succeeds
      next: (blob) => {
        // Keep link
        const link = document.createElement('a');
        link.href = URL.createObjectURL(blob);
        link.download = a.original_name;
        link.click();
        URL.revokeObjectURL(link.href);
      },
      error: this.fail,   // When it fails
    });
  }
}
