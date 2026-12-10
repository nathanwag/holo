import { api } from '../api.js';
import { html, top } from '../ui.js';
import { cardImg, TIERS } from '../cards.js';

const WHY = { day: 'Dia', week: 'Semana', dup: 'Repetidas' };

function line(p) {
  const when = `${WHY[p.kind]} ${p.day.slice(8, 10)}/${p.day.slice(5, 7)}`;
  if (p.delta > 0) {
    return html`<div class="card" style="padding:12px;display:flex;gap:12px;align-items:center">
      ${cardImg(p.card, 'high', 120)}
      <div><div class="label">${p.kind === 'dup' ? '3 REPETIDAS VIRARAM PACOTE' : 'GANHOU'}</div>
        <div class="pf" style="font-size:18px">${p.card.name}</div>
        <div class="small muted">${TIERS[p.card.tier]} · ${when}</div></div></div>`;
  }
  if (p.kind === 'dup') {
    return html`<p class="small muted" style="margin:0">${when}: ${-p.delta} cópias de ${p.card?.name ?? p.card} trocadas.</p>`;
  }
  return html`<div class="card" style="padding:12px;display:flex;gap:12px;align-items:center;border-color:var(--bad)">
    ${p.card ? html`<span style="filter:grayscale(1);opacity:.6">${cardImg(p.card, 'low', 64)}</span>` : ''}
    <div><div class="label" style="color:var(--bad)">${p.kind === 'week' ? 'META DA SEMANA NÃO BATIDA' : 'DIA INCOMPLETO'}</div>
      <div>${p.card ? html`Perdeu <b>${p.card.name}</b>` : 'Sem carta para perder'}</div>
      <div class="small muted">${when} · sequência zerada</div></div></div>`;
}

export async function view(ctx) {
  const s = await api.get('state');
  if (!s.unseen.length) { ctx.go('#/'); return { html: '' }; }
  return {
    html: html`${top('Virada', '#/')}
    <div class="content pad stack" style="padding-top:14px">
      ${s.unseen.map(line)}
      <button type="button" class="btn" data-click="done">Guardar no álbum</button>
    </div>`,
    actions: {
      async done() {
        await api.put('seen');
        ctx.go('#/');
      },
    },
  };
}
