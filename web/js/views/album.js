import { api } from '../api.js';
import { html, nav, top } from '../ui.js';
import { cardImg, TIERS, SHINY } from '../cards.js';
import { showCard } from '../viewer.js';

const actions = { show: (el) => showCard(el.dataset) };

const pct = (a, b) => (b ? Math.round(100 * a / b) : 0);

function ring(have, total) {
  const p = pct(have, total);
  return html`<span class="ring" style="--p:${Math.max(p, have ? 2 : 0)}%"><b>${p}%</b></span>`;
}

function sleeve(c) {
  const img = cardImg(c, 'high'); // a de 245px fica borrada no iPhone
  return html`<figure><button type="button" class="sleeve" data-click="show" data-id="${c.id}" data-name="${c.name}" data-tier="${c.tier}" aria-label="Ver ${c.name} grande">
    ${img}${c.tier >= SHINY ? html`<span class="shiny" aria-hidden="true">✦</span>` : ''}</button>
    ${c.count > 1 ? html`<span class="count">×${c.count}</span>` : ''}</figure>`;
}

async function setView(ctx) {
  const s = await api.get(`collection?set=${encodeURIComponent(ctx.params.set)}`);
  return {
    html: html`${top(s.set.name, '#/album')}
    <div class="content pad stack" style="padding-top:12px">
      <div class="small muted num">${s.set.have} de ${s.set.total} cartas</div>
      <div class="sleeves">${s.slots.map((c) => (c.count ? sleeve(c)
        : html`<div class="empty-slot" title="${c.name} · ${TIERS[c.tier]}">#${c.number}</div>`))}</div>
    </div>`,
    actions,
  };
}

export async function view(ctx) {
  if (ctx.params.set) return setView(ctx);
  const c = await api.get('collection');
  const started = c.sets.filter((x) => x.have > 0).sort((a, b) => b.have / b.total - a.have / a.total);
  const rest = c.sets.filter((x) => x.have === 0);
  const row = (x) => html`<a class="setrow" href="#/album?set=${encodeURIComponent(x.id)}">${ring(x.have, x.total)}
    <span style="flex:1">${x.name}<small class="num">${x.have} de ${x.total}</small></span><span class="chev" aria-hidden="true">›</span></a>`;
  return {
    html: html`<div class="content">
      <div class="head"><h1 class="title">Coleção</h1></div>
      <div class="pad stack">
        <a class="card dexcard" href="#/pokedex" aria-label="Abrir a Pokédex: ${c.dex} de ${c.dexTotal}"><div class="small muted" style="display:flex;justify-content:space-between"><span>Pokédex</span><span>abrir ›</span></div>
          <div class="big-num">${c.dex} <span class="small muted" style="font-size:18px;font-weight:400">/ ${c.dexTotal}</span></div>
          <div class="dexbar" aria-hidden="true"><i style="width:${Math.max(pct(c.dex, c.dexTotal), c.dex ? 1 : 0)}%"></i></div></a>
        ${c.recent.length ? html`<div><div class="sec">Últimas cartas</div><div class="sleeves">${c.recent.map((x) => sleeve({ ...x, count: 1 }))}</div></div>`
          : html`<p class="empty">Nenhuma carta ainda. Feche um dia para abrir o primeiro pacote.</p>`}
        ${started.length ? html`<div><div class="sec">Sets começados</div>${started.map(row)}</div>` : ''}
        <details><summary class="more">Todos os sets (${rest.length}) ›</summary>${rest.map(row)}</details>
      </div>
    </div>${nav('#/album')}`,
    actions,
  };
}
