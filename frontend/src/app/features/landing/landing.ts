import { Component, computed, inject } from '@angular/core';
import { RouterLink } from '@angular/router';
import { AuthStore } from '../../core/auth.store';
import { homeFor } from '../../core/auth.models';

@Component({
  selector: 'app-landing',
  imports: [RouterLink],
  template: `
    <nav class="lp-nav lp-wrap">
      <strong>ProjectSphere</strong>
      <span><a href="/#features">Features</a> <a href="/#roles">Roles</a></span>
      <a class="btn" [routerLink]="target()">{{ cta() }}</a>
    </nav>

    <header class="lp-hero lp-wrap">
      <span class="lp-pill">One workspace, four roles</span>
      <h1>Work moves forward <span>right here</span></h1>
      <p>Plan projects, assign tasks and follow progress in one secure workspace for your whole organization.</p>
      <a class="btn" [routerLink]="target()">{{ cta() }}</a>
    </header>

    <figure class="lp-window lp-wrap" (mousemove)="tilt($event)" (mouseleave)="rest($event)">
      <aside><strong>ProjectSphere</strong><span class="on">Dashboard</span><span>Projects</span><span>Task board</span><span>People</span></aside>
      <div>
        <div class="lp-tiles">
          @for (s of stats; track s[0]) { <div><small>{{ s[0] }}</small><b>{{ s[1] }}</b></div> }
        </div>
        @for (t of tasks; track t[0]) {
          <p class="lp-row"><span>{{ t[0] }}</span><em [class]="t[2]">{{ t[1] }}</em></p>
        }
        <figcaption>Preview with sample data</figcaption>
      </div>
    </figure>

    <div class="lp-ticker" aria-hidden="true">
      <div>@for (f of ticker; track $index) { <span>{{ f }}</span> }</div>
    </div>

    <section id="features" class="lp-section lp-wrap">
      <h2>Everything a team needs to stay on track</h2>
      <div class="lp-grid bento" (mousemove)="glow($event)">
        @for (f of features; track f[0]) { <article><h3>{{ f[0] }}</h3><p>{{ f[1] }}</p></article> }
      </div>
    </section>

    <section id="roles" class="lp-section lp-wrap">
      <h2>The right view for every role</h2>
      <div class="lp-grid four">
        @for (r of roles; track r[0]) { <article><h3>{{ r[0] }}</h3><p>{{ r[1] }}</p></article> }
      </div>
    </section>

    <footer class="lp-end">
      <h2>Ready to get back to work?</h2>
      <a class="btn" [routerLink]="target()">{{ cta() }}</a>
    </footer>
  `,
})
export class Landing {
  private auth = inject(AuthStore);
  target = computed(() => {
    const role = this.auth.role();
    return role ? homeFor(role) : this.auth.token() ? '/dashboard' : '/login';
  });
  cta = computed(() => (this.auth.token() ? 'Open dashboard' : 'Sign in'));

  // The preview leans toward the pointer.
  tilt(e: MouseEvent) {
    const el = e.currentTarget as HTMLElement;
    const box = el.getBoundingClientRect();
    const x = (e.clientX - box.left) / box.width - 0.5;
    const y = (e.clientY - box.top) / box.height - 0.5;
    el.style.transform = `perspective(1200px) rotateY(${x * 7}deg) rotateX(${-y * 7}deg)`;
  }
  rest(e: MouseEvent) {
    (e.currentTarget as HTMLElement).style.transform = '';
  }
  // A light follows the pointer across the feature tiles.
  glow(e: MouseEvent) {
    const tile = (e.target as HTMLElement).closest('article');
    if (!tile) return;
    const box = tile.getBoundingClientRect();
    tile.style.setProperty('--x', `${e.clientX - box.left}px`);
    tile.style.setProperty('--y', `${e.clientY - box.top}px`);
  }

  stats = [['Projects', '12'], ['Open tasks', '34'], ['Overdue', '2']];
  tasks = [
    ['Prepare vendor shortlist', 'In progress', 'blue'],
    ['Review route planner design', 'In review', 'amber'],
    ['Publish onboarding guide', 'Done', 'green'],
  ];
  features = [
    ['Task board', 'Drag work from to do through review to done.'],
    ['Dashboards', 'See status and overdue work at a glance.'],
    ['Notifications', 'Know when something needs your attention.'],
    ['Role-based access', 'People see and change only what their role allows.'],
    ['Private by design', 'Each organization’s data is kept separate.'],
    ['Project teams', 'Add people to projects and assign their tasks.'],
  ];
  ticker = Array(4).fill(['Task board', 'Dashboards', 'Notifications', 'Project teams', 'Secure access']).flat();
  roles = [
    ['Super Admin', 'Onboards organizations and controls their access.'],
    ['Organization Admin', 'Manages people and projects.'],
    ['Project Manager', 'Plans projects and assigns work.'],
    ['Team Member', 'Focuses on assigned tasks and updates progress.'],
  ];
}
