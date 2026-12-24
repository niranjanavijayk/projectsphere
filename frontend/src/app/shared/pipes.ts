// Imports
import { Pipe, PipeTransform } from '@angular/core';

@Pipe({ name: 'statusLabel' })

// The status label pipe class
export class StatusLabelPipe implements PipeTransform {
  // Change how a value is shown
  transform(value: string): string {
    // Keep text
    const text = value.replace(/_/g, ' ');

    // Return the result
    return text.charAt(0).toUpperCase() + text.slice(1);
  }
}

@Pipe({ name: 'timeAgo' })

// The time ago pipe class
export class TimeAgoPipe implements PipeTransform {
  // Change how a value is shown
  transform(value: string, now = Date.now()): string {
    // Keep minutes
    const minutes = Math.floor((now - new Date(value).getTime()) / 60000);

    // Check the condition
    if (minutes < 1) return 'just now';

    // Check the condition
    if (minutes < 60) return `${minutes} min ago`;

    // Check the condition
    if (minutes < 1440) return `${Math.floor(minutes / 60)} h ago`;

    // Return the result
    return `${Math.floor(minutes / 1440)} d ago`;
  }
}
