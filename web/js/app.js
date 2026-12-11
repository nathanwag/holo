import { api } from './api.js';
import { html, toString, toast, clearToast } from './ui.js';
import * as today from './views/today.js';
import * as habits from './views/habits.js';
import * as habit from './views/habit.js';
import * as habitForm from './views/habit-form.js';
import * as settings from './views/settings.js';
import * as virada from './views/virada.js';
import * as album from './views/album.js';

const routes = {
  '/': today,
  '/virada': virada,
  '/album': album,
  '/habitos': habits,
  '/habito': habit,
  '/habito/novo': habitForm,
  '/habito/editar': habitForm,
  '/ajustes': settings,
};

const view = document.getElementById('view');
let actions = {};

// iPhone na tela inicial: o iOS às vezes informa a altura sem a barra de status
// (innerHeight = tela - 47) e a barra de abas sobe. Lá o app sempre ocupa a tela
// inteira, então a altura certa é a da tela.
function fitStandalone() {
  if (!navigator.standalone) return;
  const h = matchMedia('(orientation: portrait)').matches
    ? Math.max(screen.width, screen.height) : Math.min(screen.width, screen.height);
  document.documentElement.style.setProperty('--app-h', `${h}px`);
}
fitStandalone();
addEventListener('resize', fitStandalone);
let lastPath = null;

// Foco a devolver depois de redesenhar a mesma tela (marcar um hábito recria o botão).
function focusKey() {
  const el = document.activeElement;
  if (!el || !view.contains(el) || !el.dataset.click) return null;
  return `[data-click="${el.dataset.click}"]${el.dataset.id ? `[data-id="${el.dataset.id}"]` : ''}${el.dataset.v ? `[data-v="${el.dataset.v}"]` : ''}`;
}

// Troca de tela: título da aba e foco no título da tela, como numa página nova.
function settle(path, key) {
  const h1 = view.querySelector('h1');
  document.title = h1 ? `${h1.textContent.trim()} · Holo` : 'Holo';
  if (path === lastPath) {
    if (key) view.querySelector(key)?.focus();
  } else if (lastPath !== null) clearToast({ onlyError: true }); // o erro era da tela anterior; "Backup importado" fica
  if (path !== lastPath && lastPath !== null && h1 && !view.contains(document.activeElement)) {
    h1.tabIndex = -1;
    h1.focus({ preventScroll: true });
  }
  lastPath = path;
}

async function render() {
  const [path, query = ''] = location.hash.slice(1).split('?');
  const route = routes[path || '/'] ?? today;
  const params = Object.fromEntries(new URLSearchParams(query));
  const ctx = { path: path || '/', params, refresh: render, go: (h) => { if (location.hash === h) render(); else location.hash = h; } };
  const key = focusKey();
  try {
    const out = await route.view(ctx);
    actions = out.actions ?? {};
    view.innerHTML = toString(out.html);
    out.mount?.(view);
  } catch (e) {
    actions = { retry: () => render() };
    view.innerHTML = toString(html`<div class="content pad stack" style="padding-top:48px">
      <h1 class="title">Não deu para carregar</h1>
      <p class="muted" style="margin:0">Confira se você está na rede do servidor ou no Tailscale e tente de novo. (${e.message})</p>
      <button type="button" class="btn" data-click="retry">Tentar de novo</button></div>`);
  }
  settle(path || '/', key);
}

// Ao abrir (ou voltar ao app): se a virada trouxe cartas ganhas ou perdidas
// que o jogador ainda não viu, abre nela.
async function arrive() {
  try {
    const s = await api.get('state');
    if (s.unseen.length) location.hash = '#/virada';
  } catch { /* sem servidor: a tela mostra o erro */ }
}

// Um handler só no #view: os filhos são recriados a cada render.
for (const type of ['click', 'change', 'submit']) {
  view.addEventListener(type, async (ev) => {
    const el = ev.target.closest(`[data-${type}]`);
    if (!el) return;
    const fn = actions[el.dataset[type]];
    if (!fn) return;
    if (type === 'submit') ev.preventDefault();
    try {
      await fn(el, ev);
    } catch (e) {
      toast(`${e.message}. Tente de novo.`, { error: true });
    }
  });
}

window.addEventListener('hashchange', render);
document.addEventListener('visibilitychange', async () => {
  if (document.hidden) return;
  await arrive();
  render();
});
arrive().then(render);

