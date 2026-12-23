import { ChangeDetectionStrategy, Component, ElementRef, input, viewChild } from '@angular/core';

/** Modal with a heading, shared by the "add" forms. */
@Component({
  selector: 'app-dialog',
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `<dialog #box [attr.aria-label]="heading()"><h2>{{ heading() }}</h2><ng-content /></dialog>`,
})
export class Dialog {
  heading = input.required<string>();
  private box = viewChild.required<ElementRef<HTMLDialogElement>>('box');
  showModal() { this.box().nativeElement.showModal(); }
  close() { this.box().nativeElement.close(); }
}
