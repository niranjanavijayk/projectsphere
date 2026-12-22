import { Directive, ElementRef, TemplateRef, ViewContainerRef, afterNextRender, effect, inject, input } from '@angular/core';
import { AuthStore } from '../core/auth.store';

/** Shows content only to the listed roles. The API still enforces access. */
@Directive({ selector: '[appHasRole]' })
export class HasRoleDirective {
  appHasRole = input.required<string[]>();
  constructor() {
    const template = inject(TemplateRef);
    const view = inject(ViewContainerRef);
    const auth = inject(AuthStore);
    effect(() => {
      view.clear();
      if (this.appHasRole().includes(auth.role() ?? '')) view.createEmbeddedView(template);
    });
  }
}

@Directive({ selector: '[appAutofocus]' })
export class AutofocusDirective {
  constructor() {
    const element = inject<ElementRef<HTMLElement>>(ElementRef);
    afterNextRender(() => element.nativeElement.focus());
  }
}
