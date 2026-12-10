import { api } from '../api.js';
import { html, nav, top } from '../ui.js';
import { cardImg, TIERS } from '../cards.js';

function bar(have, total) {
  return html`<span class="bar" style="display:block;margin-top:4px"><span style="width:${total ? Math.round(100 * have / total) : 0}%"></span></span>`;
}

export async function view(ctx) {
  const c = await api.get('collection');
  const setId = ctx.params.set;
  if (setId) {
    const set = c.sets.find((x) => x.id === setId);
    const mine = c.cards.filter((x) => x.set === setId);
    return {
      html: html`${top(set?.name ?? setId, '#/album')}
      <div class="content pad stack" style="padding-top:14px">
        <div class="small muted">${set?.have ?? 0} de ${set?.total ?? 0} cartas</div>
        <div class="grid" style="grid-template-columns:repeat(3,minmax(0,1fr));gap:8px">${mine.map((x) => html`
          <figure style="margin:0">${cardImg(x, 'low', 140)}
            <figcaption class="small muted">${x.name}${x.count > 1 ? ` ×${x.count}` : ''} · ${TIERS[x.tier]}</figcaption></figure>`)}</div>
      </div>`,
    };
  }
  const started = c.sets.filter((x) => x.have > 0);
  const rest = c.sets.filter((x) => x.have === 0);
  const row = (x) => html`<a class="row" href="#/album?set=${encodeURIComponent(x.id)}">
    <span style="flex:1;min-width:0"><span style="display:block">${x.name}</span>${bar(x.have, x.total)}</span>
    <span class="small muted">${x.have}/${x.total}</span></a>`;
  return {
    html: html`<div class="content">
      <div class="head"><h1 class="title">Álbum</h1></div>
      <div class="pad stack">
        <div class="card" style="padding:12px"><div class="label">POKÉDEX</div>
          <div class="big-num">${c.dex}<span class="small muted"> / ${c.dexTotal}</span></div>${bar(c.dex, c.dexTotal)}</div>
        ${started.length ? html`<div><div class="sec">SETS COMEÇADOS</div><div class="card">${started.map(row)}</div></div>`
          : html`<p class="empty">Nenhuma carta ainda. Complete um dia para abrir o primeiro pacote.</p>`}
        <details><summary class="sec" style="cursor:pointer">TODOS OS SETS (${rest.length})</summary><div class="card">${rest.map(row)}</div></details>
      </div>
    </div>${nav('#/album')}`,
  };
}
