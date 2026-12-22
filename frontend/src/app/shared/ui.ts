import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { StatusLabelPipe } from './pipes';

@Component({
  selector: 'app-card',
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `<section class="panel"><h2>{{ heading() }}</h2><ng-content /></section>`,
})
export class Card { heading = input.required<string>(); }

@Component({
  selector: 'app-status-badge',
  imports: [StatusLabelPipe],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `<span class="tag">{{ status() | statusLabel }}</span>`,
})
export class StatusBadge { status = input.required<string>(); }

@Component({
  selector: 'app-empty-state',
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `<p role="status">{{ message() }}</p>`,
})
export class EmptyState { message = input.required<string>(); }
