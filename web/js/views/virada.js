import { api } from '../api.js';
import { html, top, toString } from '../ui.js';
import { cardImg, TIERS, SHINY } from '../cards.js';

const BACK = { day: 'DIA', week: 'SEMANA', dup: 'REPETIDAS' };
const date = (d) => `${d.slice(8, 10)}/${d.slice(5, 7)}`;
const RARE = 2;
const still = () => matchMedia('(prefers-reduced-motion: reduce)').matches;
const wait = (ms) => new Promise((r) => setTimeout(r, still() ? 0 : ms));
const SPARK = html`<svg width="12" height="12" viewBox="0 0 24 24" aria-hidden="true"><path fill="currentColor" d="M12 0C12 7 17 12 24 12 17 12 12 17 12 24 12 17 7 12 0 12 7 12 12 7 12 0Z"/></svg>`;

// Como a carta abre (DESIGN.md › Abrir carta rara): o verso nunca entrega a raridade.
const reveal = (p) => (p.card.tier >= SHINY ? 'stage' : p.card.tier >= RARE || p.kind === 'week' ? 'charge' : 'plain');

function pack(p, i) {
  return html`<div>
    <button type="button" class="flip" data-click="flip" data-i="${i}" aria-pressed="false" aria-label="Abrir carta: ${BACK[p.kind].toLowerCase()} ${date(p.day)}">
      <span class="in"><span class="back-face" aria-hidden="true">${BACK[p.kind]}</span><span class="face">${cardImg(p.card, 'high')}<span class="sheen" aria-hidden="true"></span></span></span>
    </button>
    <p class="flip-cap" aria-live="polite">${BACK[p.kind].toLowerCase()} ${date(p.day)}</p>
  </div>`;
}

function loss(p) {
  const why = p.kind === 'week' ? `A meta da semana até ${date(p.day)} não bateu.` : `O dia ${date(p.day)} ficou incompleto. A sequência voltou a zero.`;
  return html`<div class="loss">
    ${p.card ? cardImg(p.card, 'low', 'lost') : ''}
    <div><b>${p.card ? `−1 ${p.card.name}` : 'Nada para perder'}</b><small>${why}</small></div></div>`;
}

// Ultra rara e especial: vira grande no centro e fica balançando até o toque.
function spotlight(p) {
  return new Promise((done) => {
    const d = document.createElement('dialog');
    d.className = 'spot';
    d.setAttribute('aria-label', `${TIERS[p.card.tier]}: ${p.card.name}`);
    d.innerHTML = toString(html`<div class="big"><div class="sway"><span class="in"><span class="back-face" aria-hidden="true">${BACK[p.kind]}</span>
      <span class="face">${cardImg(p.card, 'high')}<span class="sheen" aria-hidden="true"></span></span></span></div></div>
      <p class="spot-label">${SPARK} ${TIERS[p.card.tier].toUpperCase()} · ${p.card.name}</p>
      <button type="button" class="spot-ok">Guardar</button>`);
    const close = () => { d.close(); d.remove(); done(); };
    d.addEventListener('click', close);
    d.addEventListener('cancel', (e) => { e.preventDefault(); close(); });
    document.body.append(d);
    d.showModal();
    requestAnimationFrame(() => requestAnimationFrame(() => d.classList.add('open')));
  });
}

export async function view(ctx) {
  const s = await api.get('state');
  if (!s.unseen.length) { ctx.go('#/'); return { html: '' }; }
  const gains = s.unseen.filter((p) => p.delta > 0 && p.card);
  const losses = s.unseen.filter((p) => p.delta <= 0 && p.kind !== 'dup');
  const traded = s.unseen.filter((p) => p.delta < 0 && p.kind === 'dup');
  const title = gains.length ? `${gains.length} ${gains.length === 1 ? 'carta nova' : 'cartas novas'}` : 'Sem carta nova';
  const show = (el, p) => {
    el.setAttribute('aria-pressed', 'true');
    el.nextElementSibling.textContent = `${p.card.name} · ${TIERS[p.card.tier]}`;
  };
  return {
    html: html`${top('Virada', '#/', '', false)}
    <div class="content pad stack" style="padding-top:12px">
      <div class="stage"><h1>${title}</h1><p>${gains.length ? 'Toque para abrir.' : 'Nenhum dia fechou completo.'}</p>
        ${gains.length ? html`<div class="duo">${gains.map(pack)}</div>` : ''}</div>
      ${traded.map((p) => html`<p class="small muted" style="margin:0">3 repetidas de ${p.card?.name ?? p.card} viraram uma carta nova.</p>`)}
      ${losses.map(loss)}
      <button type="button" class="btn" data-click="done">Guardar na coleção</button>
    </div>`,
    actions: {
      async flip(el) {
        if (el.getAttribute('aria-pressed') !== 'false') return;
        const p = gains[Number(el.dataset.i)];
        el.setAttribute('aria-pressed', 'mixed'); // abrindo: ignora toques repetidos
        const how = reveal(p);
        if (how === 'stage') {
          await spotlight(p);
          el.classList.add('instant');
          show(el, p);
          return;
        }
        if (how === 'charge') {
          el.classList.add('charge');
          await wait(700);
          el.classList.remove('charge');
          el.classList.add('pop', 'shine');
        }
        show(el, p);
      },
      async done() {
        await api.put('seen');
        ctx.go('#/album');
      },
    },
  };
}
