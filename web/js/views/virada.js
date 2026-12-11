import { api } from '../api.js';
import { html, top } from '../ui.js';
import { cardImg, TIERS, SHINY } from '../cards.js';

const BACK = { day: 'DIA', week: 'SEMANA', dup: 'REPETIDAS' };
const date = (d) => `${d.slice(8, 10)}/${d.slice(5, 7)}`;

function pack(p) {
  const holo = p.kind === 'week' || p.card.tier >= SHINY;
  return html`<div>
    <button type="button" class="flip ${holo ? 'holo' : ''}" data-click="flip" aria-pressed="false" aria-label="Abrir carta: ${BACK[p.kind].toLowerCase()} ${date(p.day)}">
      <span class="in"><span class="back-face" aria-hidden="true">${BACK[p.kind]}</span><span class="face">${cardImg(p.card, 'high')}</span></span>
    </button>
    <p class="flip-cap" aria-live="polite" data-cap="${p.card.name} · ${TIERS[p.card.tier]}">${BACK[p.kind].toLowerCase()} ${date(p.day)}</p>
  </div>`;
}

function loss(p) {
  const why = p.kind === 'week' ? `A meta da semana até ${date(p.day)} não bateu.` : `O dia ${date(p.day)} ficou incompleto. A sequência voltou a zero.`;
  return html`<div class="loss">
    ${p.card ? cardImg(p.card, 'low', 'lost') : ''}
    <div><b>${p.card ? `−1 ${p.card.name}` : 'Nada para perder'}</b><small>${why}</small></div></div>`;
}

export async function view(ctx) {
  const s = await api.get('state');
  if (!s.unseen.length) { ctx.go('#/'); return { html: '' }; }
  const gains = s.unseen.filter((p) => p.delta > 0 && p.card);
  const losses = s.unseen.filter((p) => p.delta <= 0 && p.kind !== 'dup');
  const traded = s.unseen.filter((p) => p.delta < 0 && p.kind === 'dup');
  const title = gains.length ? `${gains.length} ${gains.length === 1 ? 'carta nova' : 'cartas novas'}` : 'Sem carta nova';
  return {
    html: html`${top('Virada', '#/', '', false)}
    <div class="content pad stack" style="padding-top:12px">
      <div class="stage"><h1>${title}</h1><p>${gains.length ? 'Toque para abrir.' : 'Nenhum dia fechou completo.'}</p>
        ${gains.length ? html`<div class="duo">${gains.map(pack)}</div>` : ''}</div>
      ${traded.map((p) => html`<p class="small muted" style="margin:0">3 repetidas de ${p.card?.name ?? p.card} viraram um pacote.</p>`)}
      ${losses.map(loss)}
      <button type="button" class="btn" data-click="done">Guardar na coleção</button>
    </div>`,
    actions: {
      flip(el) {
        if (el.getAttribute('aria-pressed') === 'true') return;
        el.setAttribute('aria-pressed', 'true');
        const cap = el.nextElementSibling;
        cap.textContent = cap.dataset.cap;
      },
      async done() {
        await api.put('seen');
        ctx.go('#/album');
      },
    },
  };
}
