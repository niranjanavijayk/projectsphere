// Imports
import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { StatusLabelPipe } from './pipes';

// Component settings: tag, imports and HTML
@Component({
  selector: 'app-card',                              // Tag name of this component
  changeDetection: ChangeDetectionStrategy.OnPush,   // Redraw only when needed

  // The HTML of this screen starts here
  template: `<section class="panel"><h2>{{ heading() }}</h2><ng-content /></section>`,
})

// The card class
export class Card { heading = input.required<string>(); }

// Component settings: tag, imports and HTML
@Component({
  selector: 'app-status-badge',                                        // Tag name of this component
  imports: [StatusLabelPipe],                                          // Things the template uses
  changeDetection: ChangeDetectionStrategy.OnPush,                     // Redraw only when needed
  template: `<span class="tag">{{ status() | statusLabel }}</span>`,   // The HTML of this screen starts here
})

// The status badge class
export class StatusBadge { status = input.required<string>(); }

// Component settings: tag, imports and HTML
@Component({
  selector: 'app-empty-state',                        // Tag name of this component
  changeDetection: ChangeDetectionStrategy.OnPush,    // Redraw only when needed
  template: `<p role="status">{{ message() }}</p>`,   // The HTML of this screen starts here
})

// The empty state class
export class EmptyState { message = input.required<string>(); }
