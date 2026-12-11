import { api } from '../api.js';
import { html, top } from '../ui.js';

const num = (n) => `#${String(n).padStart(4, '0')}`;

// Quem o jogador não tem aparece em silhueta, sem nome.
function cell(s) {
  return html`<figure class="mon ${s.have ? 'have' : ''}">
    <img src="api/pokemon/${s.n}" alt="${s.have ? s.name : ''}" width="96" height="96" loading="lazy" decoding="async">
    <figcaption><span class="num">${num(s.n)}</span>${s.have ? html`<b>${s.name}</b>` : ''}</figcaption></figure>`;
}

export async function view() {
  const p = await api.get('pokedex');
  const first = p.gens.findIndex((g) => g.have > 0);
  return {
    html: html`${top('Pokédex', '#/album')}
    <div class="content pad stack" style="padding-top:12px">
      <div class="card" style="padding:16px;border-radius:18px"><div class="small muted">Pokémon liberados</div>
        <div class="big-num">${p.have} <span class="small muted" style="font-size:18px;font-weight:400">/ ${p.total}</span></div></div>
      ${p.gens.map((g, i) => html`<details class="gen" ${i === Math.max(first, 0) ? 'open' : ''}>
        <summary><span>${g.name}</span><span class="small muted num">${g.have} de ${g.to - g.from + 1}</span></summary>
        <div class="mons">${p.species.slice(g.from - 1, g.to).map(cell)}</div></details>`)}
    </div>`,
  };
}
