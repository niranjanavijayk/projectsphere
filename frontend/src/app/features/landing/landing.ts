import { Component, computed, inject } from '@angular/core';
import { RouterLink } from '@angular/router';
import { homeFor } from '../../core/auth.models';
import { AuthStore } from '../../core/auth.store';

@Component({
  selector: 'app-landing',
  imports: [RouterLink],
  template: `
    <div class="top">
      <strong>ProjectSphere</strong>
      <a class="btn" [routerLink]="target()">{{ cta() }}</a>
    </div>

    <section class="hero">
      <div>
        <h1>Every team’s work, in its own private space.</h1>
        <p>Plan projects, assign tasks and see what is overdue. Each organization sees only its own data.</p>
        <a class="btn" [routerLink]="target()">{{ cta() }}</a>
      </div>
      <div class="board" aria-label="Example task board">
        @for (col of board; track col.name) {
          <div>
            <h3>{{ col.name }}</h3>
            @for (task of col.tasks; track task) {
              <p>{{ task }}</p>
            }
          </div>
        }
      </div>
    </section>

    <section class="band">
      <h2>One sign-in, four views</h2>
      <dl>
        @for (r of roles; track r.name) {
          <div>
            <dt>{{ r.name }}</dt>
            <dd>{{ r.text }}</dd>
          </div>
        }
      </dl>
    </section>

    <section class="band">
      <h2>Built for accountability</h2>
      <p>Role-based access, task comments, file attachments, notifications and an audit history.</p>
    </section>
  `,
})
export class Landing {
  private auth = inject(AuthStore);
  private signedIn = computed(() => !!this.auth.token());
  target = computed(() => {
    const role = this.auth.role();
    return role ? homeFor(role) : this.signedIn() ? '/dashboard' : '/login';
  });
  cta = computed(() => (this.signedIn() ? 'Open dashboard' : 'Sign in'));

  board = [
    { name: 'To do', tasks: ['Plan warehouse move', 'Draft vendor list'] },
    { name: 'In progress', tasks: ['Route planner screen'] },
    { name: 'Done', tasks: ['Kick-off meeting'] },
  ];
  roles = [
    { name: 'Super Admin', text: 'Onboards organizations and switches them on or off.' },
    { name: 'Organization Admin', text: 'Manages people and projects in one organization.' },
    { name: 'Project Manager', text: 'Runs projects and assigns the work.' },
    { name: 'Team Member', text: 'Sees assigned tasks and updates their status.' },
  ];
}
