export function startEffects(host: HTMLElement): () => void {
  const off = new AbortController();
  const opt = { signal: off.signal };
  const q = (s: string) => Array.from(host.querySelectorAll<HTMLElement>(s));
  const root = q('.landing')[0];
  const calm = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const fine = matchMedia('(pointer: fine)').matches;

  q('[data-go]').forEach(b => b.addEventListener('click', () =>
    q('#' + b.dataset['go'])[0]?.scrollIntoView({ behavior: calm ? 'auto' : 'smooth' }), opt));
  addEventListener('scroll', () => root.classList.toggle('is-scrolled', scrollY > 20), { ...opt, passive: true });
  q('[data-top]')[0]?.addEventListener('click', () => scrollTo({ top: 0, behavior: calm ? 'auto' : 'smooth' }), opt);

  // Ring: its shine turns toward the pointer, and a click sends a pulse outward.
  const ring = q('.ring')[0], band = q('.ring__layer--band')[0], line = q('.ring__layer--line')[0];
  let angle = 0, target = 0, frame = 0;
  const ease = () => {
    angle += (target - angle) * 0.09;
    band.style.rotate = `${angle}deg`;
    line.style.rotate = `${angle * 1.5}deg`;
    frame = Math.abs(target - angle) > 0.05 ? requestAnimationFrame(ease) : 0;
  };
  const aim = (to: number) => { target = to; if (!frame) frame = requestAnimationFrame(ease); };
  const follow = (e: PointerEvent) => {
    const r = ring.getBoundingClientRect();
    const at = Math.atan2(e.clientY - r.top - r.height / 2, e.clientX - r.left - r.width / 2) * 180 / Math.PI;
    // 118 degrees is where the shine sits at rest.
    aim(Math.max(-50, Math.min(50, at - 118)));
  };
  const pulse = () => {
    if (calm) return;
    const wave = document.createElement('i');
    // Copy the component's style-scope attribute so its styles apply.
    for (const a of Array.from(band.attributes)) if (a.name.startsWith('_ng')) wave.setAttribute(a.name, '');
    wave.className = 'ring__pulse';
    ring.append(wave);
    wave.animate([{ scale: 1, opacity: 0.9 }, { scale: 1.45, opacity: 0 }], { duration: 900, easing: 'ease-out' })
      .onfinish = () => wave.remove();
  };
  if (!calm) {
    const hero = q('.hero')[0];
    hero.addEventListener('pointermove', follow, opt);
    hero.addEventListener('pointerdown', follow, opt);
    hero.addEventListener('pointerleave', () => aim(0), opt);
  }
  ring.addEventListener('click', pulse, opt);
  ring.addEventListener('keydown', e => {
    if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); pulse(); }
  }, opt);

  // Underline the nav link of the section on screen.
  const links = q('[data-go]');
  addEventListener('scroll', () => links.forEach(l => {
    const r = q('#' + l.dataset['go'])[0].getBoundingClientRect();
    l.classList.toggle('is-current', r.top < innerHeight / 2 && r.bottom > innerHeight / 3);
  }), { ...opt, passive: true });

  // Dashboard preview: sidebar highlights its figures, each figure replays its count.
  const tabs = q('[data-tab]'), stats = q('[data-group]');
  tabs.forEach(t => t.addEventListener('click', () => {
    tabs.forEach(o => {
      o.classList.toggle('dashboard__item--active', o === t);
      o.setAttribute('aria-pressed', String(o === t));
    });
    const tab = t.dataset['tab'];
    stats.forEach(s => s.classList.toggle('is-dim', tab !== 'dashboard' && s.dataset['group'] !== tab));
  }, opt));
  const running = new Map<HTMLElement, number>();
  const count = (el: HTMLElement) => {
    if (calm) return;
    const end = Number(el.dataset['count']), start = performance.now();
    cancelAnimationFrame(running.get(el) ?? 0);
    const tick = (now: number) => {
      const p = Math.min(Math.max((now - start) / 800, 0), 1);
      el.textContent = String(Math.round(end * (1 - (1 - p) ** 3)));
      if (p < 1) running.set(el, requestAnimationFrame(tick));
    };
    running.set(el, requestAnimationFrame(tick));
  };
  stats.forEach(s => s.addEventListener('click', () => count(s.querySelector<HTMLElement>('[data-count]')!), opt));

  if (fine && !calm) {
    // Buttons lean toward the pointer; each figure's highlight turns to face it.
    q('.button').forEach(el => {
      el.addEventListener('pointermove', e => {
        const r = el.getBoundingClientRect();
        el.style.translate = `${(e.clientX - r.left - r.width / 2) * 0.12}px ${(e.clientY - r.top - r.height / 2) * 0.2}px`;
      }, opt);
      el.addEventListener('pointerleave', () => (el.style.translate = ''), opt);
    });
    stats.forEach(el => {
      el.addEventListener('pointermove', e => {
        const r = el.getBoundingClientRect();
        const at = Math.atan2(e.clientY - r.top - r.height / 2, e.clientX - r.left - r.width / 2);
        el.style.setProperty('--angle', `${at * 180 / Math.PI}deg`);
      }, opt);
      el.addEventListener('pointerleave', () => el.style.removeProperty('--angle'), opt);
    });
  }

  q('.js-glow').forEach(c => c.addEventListener('pointermove', e => {
    const r = c.getBoundingClientRect();
    c.style.setProperty('--mx', `${e.clientX - r.left}px`);
    c.style.setProperty('--my', `${e.clientY - r.top}px`);
  }, opt));

  if (fine && !calm) {
    root.addEventListener('pointermove', e => {
      ring.style.setProperty('--px', String(e.clientX / innerWidth - 0.5));
      ring.style.setProperty('--py', String(e.clientY / innerHeight - 0.5));
    }, opt);
    q('.js-tilt').forEach(c => {
      c.addEventListener('pointermove', e => {
        const r = c.getBoundingClientRect();
        const x = (e.clientX - r.left) / r.width, y = (e.clientY - r.top) / r.height;
        c.style.setProperty('--mx', x * 100 + '%');
        c.style.setProperty('--my', y * 100 + '%');
        c.style.transform = `perspective(900px) rotateX(${(0.5 - y) * 4}deg) rotateY(${(x - 0.5) * 4}deg)`;
      }, opt);
      c.addEventListener('pointerleave', () => (c.style.transform = ''), opt);
    });
  }

  let seen: IntersectionObserver | undefined;
  if (!calm) {
    seen = new IntersectionObserver(list => list.forEach(i => {
      if (i.isIntersecting) { i.target.classList.add('is-visible'); i.target.querySelectorAll<HTMLElement>('[data-count]').forEach(count); seen?.unobserve(i.target); }
    }), { threshold: 0.15 });
    root.classList.add('is-motion');
    q('.js-reveal').forEach(el => seen?.observe(el));
  }
  return () => { cancelAnimationFrame(frame); running.forEach(cancelAnimationFrame); off.abort(); seen?.disconnect(); };
}
