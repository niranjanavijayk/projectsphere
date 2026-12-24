// Imports
import { Directive, ElementRef, TemplateRef, ViewContainerRef, afterNextRender, effect, inject, input } from '@angular/core';
import { AuthStore } from '../core/auth.store';

/** Shows content only to the listed roles. The API still enforces access. */
@Directive({ selector: '[appHasRole]' })

// The has role directive class
export class HasRoleDirective {
  // Value received from the parent component
  appHasRole = input.required<string[]>();
  // Runs when the component is created
  constructor() {
    // Keep template
    const template = inject(TemplateRef);

    // Keep view
    const view = inject(ViewContainerRef);

    // Keep auth
    const auth = inject(AuthStore);
    effect(() => {
      view.clear();

      // Check the condition
      if (this.appHasRole().includes(auth.role() ?? '')) view.createEmbeddedView(template);
    });
  }
}

@Directive({ selector: '[appAutofocus]' })

// The autofocus directive class
export class AutofocusDirective {
  // Runs when the component is created
  constructor() {
    // Keep element
    const element = inject<ElementRef<HTMLElement>>(ElementRef);
    afterNextRender(() => element.nativeElement.focus());
  }
}
