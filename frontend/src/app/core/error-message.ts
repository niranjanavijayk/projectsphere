import { HttpErrorResponse } from '@angular/common/http';

export function errorMessage(err: HttpErrorResponse): string {
  if (err.status === 0 || err.status >= 500) return 'Cannot reach the server. Check that the backend is running.';
  if (err.status === 403) return 'You do not have permission to do this.';
  return err.error?.message ?? 'Something went wrong. Try again.';
}
