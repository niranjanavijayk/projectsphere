// Imports
import { AfterViewInit, Component, ElementRef, OnDestroy, inject } from '@angular/core';
import { RouterLink } from '@angular/router';
import { startEffects } from './landing.effects';

@Component({
  selector: 'app-landing-chrome',   // Tag name of this component
  imports: [RouterLink],            // Things the template uses
  templateUrl: './landing.component.html',
  styleUrl: './landing.component.scss',
})

// The landing component class
export class LandingComponent implements AfterViewInit, OnDestroy {
  private host: ElementRef<HTMLElement> = inject(ElementRef);
  private stop?: () => void;
  // Start animations when the HTML is ready
  ngAfterViewInit() { this.stop = startEffects(this.host.nativeElement); }
  // Stop them when leaving the page
  ngOnDestroy() { this.stop?.(); }
}
