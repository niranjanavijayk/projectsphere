// Imports
import { Component, computed, inject } from '@angular/core';
import { RouterLink } from '@angular/router';
import { AuthStore } from '../../core/auth.store';
import { homeFor } from '../../core/auth.models';

@Component({
  selector: 'app-landing',   // Tag name of this component
  imports: [RouterLink],     // Things the template uses
  template: `
    <nav class="lp-nav lp-wrap">
      <!-- Bold text -->
      <strong>ProjectSphere</strong>
      <!-- Small text -->
      <span><a href="/#features">Features</a> <a href="/#roles">Roles</a></span>
      <a class="btn" [routerLink]="target()">{{ cta() }}</a>
    </nav>

    <header class="lp-hero lp-wrap">
      <!-- Small text -->
      <span class="lp-pill">One workspace, four roles</span>
      <!-- Heading -->
      <h1>Work moves forward <span>right here</span></h1>
      <!-- Line of text -->
      <p>Plan projects, assign tasks and follow progress in one secure workspace for your whole organization.</p>
      <a class="btn" [routerLink]="target()">{{ cta() }}</a>
    </header>

    <figure class="lp-window lp-wrap" (mousemove)="tilt($event)" (mouseleave)="rest($event)">
      <aside><strong>ProjectSphere</strong><span class="on">Dashboard</span><span>Projects</span><span>Task board</span><span>People</span></aside>
      <!-- Box that groups things -->
      <div>
        <!-- Box that groups things -->
        <div class="lp-tiles">
          @for (s of stats; track s[0]) { <div><small>{{ s[0] }}</small><b>{{ s[1] }}</b></div> }
        </div>
        <!-- Repeat for each item -->
        @for (t of tasks; track t[0]) {
          <!-- Line of text -->
          <p class="lp-row"><span>{{ t[0] }}</span><em [class]="t[2]">{{ t[1] }}</em></p>
        }
        <figcaption>Preview with sample data</figcaption>
      </div>
    </figure>

    <!-- Box that groups things -->
    <div class="lp-ticker" aria-hidden="true">
      <!-- Box that groups things -->
      <div>@for (f of ticker; track $index) { <span>{{ f }}</span> }</div>
    </div>

    <!-- Section of the page -->
    <section id="features" class="lp-section lp-wrap">
      <!-- Heading -->
      <h2>Everything a team needs to stay on track</h2>
      <!-- Box that groups things -->
      <div class="lp-grid bento" (mousemove)="glow($event)">
        @for (f of features; track f[0]) { <article><h3>{{ f[0] }}</h3><p>{{ f[1] }}</p></article> }
      </div>
    </section>

    <!-- Section of the page -->
    <section id="roles" class="lp-section lp-wrap">
      <!-- Heading -->
      <h2>The right view for every role</h2>
      <!-- Box that groups things -->
      <div class="lp-grid four">
        @for (r of roles; track r[0]) { <article><h3>{{ r[0] }}</h3><p>{{ r[1] }}</p></article> }
      </div>
    </section>

    <footer class="lp-end">
      <!-- Heading -->
      <h2>Ready to get back to work?</h2>
      <a class="btn" [routerLink]="target()">{{ cta() }}</a>
    </footer>
  `,
})

// The landing class
export class Landing {
  // Get the auth service
  private auth = inject(AuthStore);

  // Target is worked out automatically
  target = computed(() => {
    // Keep role
    const role = this.auth.role();

    // Return the result
    return role ? homeFor(role) : this.auth.token() ? '/dashboard' : '/login';
  });

  // Cta is worked out automatically
  cta = computed(() => (this.auth.token() ? 'Open dashboard' : 'Sign in'));

  // The preview leans toward the pointer.
  tilt(e: MouseEvent) {
    // Keep el
    const el = e.currentTarget as HTMLElement;

    // Keep box
    const box = el.getBoundingClientRect();

    // Keep x
    const x = (e.clientX - box.left) / box.width - 0.5;

    // Keep y
    const y = (e.clientY - box.top) / box.height - 0.5;
    el.style.transform = `perspective(1200px) rotateY(${x * 7}deg) rotateX(${-y * 7}deg)`;
  }

  // Rest
  rest(e: MouseEvent) {
    (e.currentTarget as HTMLElement).style.transform = '';
  }
  // A light follows the pointer across the feature tiles.
  glow(e: MouseEvent) {
    // Keep tile
    const tile = (e.target as HTMLElement).closest('article');

    // Check the condition
    if (!tile) return;

    // Keep box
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
