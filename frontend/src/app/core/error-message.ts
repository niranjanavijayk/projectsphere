// Imports
import { HttpErrorResponse } from '@angular/common/http';

export function errorMessage(err: HttpErrorResponse): string {
  // Check the condition
  if (err.status === 0 || err.status >= 500) return 'Cannot reach the server. Check that the backend is running.';

  // Check the condition
  if (err.status === 403) return 'You do not have permission to do this.';

  // Return the result
  return err.error?.message ?? 'Something went wrong. Try again.';
}
