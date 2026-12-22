import { AfterViewInit, Component, ElementRef, OnDestroy, inject } from '@angular/core';
import { RouterLink } from '@angular/router';
import { startEffects } from './landing.effects';

@Component({
  selector: 'app-landing-chrome',
  imports: [RouterLink],
  templateUrl: './landing.component.html',
  styleUrl: './landing.component.scss',
})
export class LandingComponent implements AfterViewInit, OnDestroy {
  private host: ElementRef<HTMLElement> = inject(ElementRef);
  private stop?: () => void;
  ngAfterViewInit() { this.stop = startEffects(this.host.nativeElement); }
  ngOnDestroy() { this.stop?.(); }
}
