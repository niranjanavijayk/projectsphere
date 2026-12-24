// TEST: checks pipes

import { StatusLabelPipe, TimeAgoPipe } from './pipes';

describe('pipes', () => {
  it('formats a status', () => {
    expect(new StatusLabelPipe().transform('in_progress')).toBe('In progress');
  });
  it('describes elapsed time', () => {
    const now = Date.parse('2026-01-01T02:00:00Z');
    expect(new TimeAgoPipe().transform('2026-01-01T00:00:00Z', now)).toBe('2 h ago');
  });
});
