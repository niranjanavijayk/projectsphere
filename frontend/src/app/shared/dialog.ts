// Imports
import { ChangeDetectionStrategy, Component, ElementRef, input, viewChild } from '@angular/core';

/** Modal with a heading, shared by the "add" forms. */
// Component settings: tag, imports and HTML
@Component({
  selector: 'app-dialog',                            // Tag name of this component
  changeDetection: ChangeDetectionStrategy.OnPush,   // Redraw only when needed

  // The HTML of this screen starts here
  template: `<dialog #box [attr.aria-label]="heading()"><h2>{{ heading() }}</h2><ng-content /></dialog>`,
})

// The dialog class
export class Dialog {
  // Value received from the parent component
  heading = input.required<string>();
  private box = viewChild.required<ElementRef<HTMLDialogElement>>('box');
  // Open the popup
  showModal() { this.box().nativeElement.showModal(); }
  // Close the popup
  close() { this.box().nativeElement.close(); }
}
