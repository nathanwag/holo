import { api } from '../api.js';
import { html, nav } from '../ui.js';
import { cardImg } from '../cards.js';

export async function view(ctx) {
  const s = await api.get('state');
  const daily = s.items.filter((i) => i.schedule.kind !== 'weekly');
  const weekly = s.items.filter((i) => i.schedule.kind === 'weekly');
  const row = (i, sub) => html`
    <div class="row" style="padding:2px 12px 2px 2px">
      <button type="button" class="chk" data-click="toggle" data-id="${i.habit.id}" data-done="${i.done}" aria-pressed="${i.done}"
        aria-label="${i.done ? 'Desmarcar' : 'Marcar'} ${i.habit.name}"><span class="box"></span></button>
      <a href="#/habito?id=${i.habit.id}" style="flex:1;min-width:0;color:var(--text);text-decoration:none">
        <span style="display:block;font-weight:600">${i.habit.name}</span>
        <span class="small muted">${sub}</span></a>
    </div>`;
  const last = s.unseen.at(-1);
  return {
    html: html`<div class="content">
      <div class="head"><h1 class="title">Hoje</h1></div>
      <div class="pad stack">
        <a class="card" href="#/album" style="display:flex;gap:14px;align-items:center;padding:12px;color:var(--text);text-decoration:none">
          <div style="flex:1;min-width:0">
            <div class="label">POKÉDEX</div>
            <div class="big-num">${s.dex}<span class="small muted"> / ${s.dexTotal}</span></div>
            <div class="small muted">${s.owned} cartas · sequência de ${s.streak} ${s.streak === 1 ? 'dia' : 'dias'}</div>
          </div>
          ${last?.card ? cardImg(last.card, 'low', 64) : ''}
        </a>
        ${s.unseen.length ? html`<a class="btn" href="#/virada">Ver a virada (${s.unseen.length})</a>` : ''}
        <div>
          <div class="sec" style="display:flex;justify-content:space-between"><span>DO DIA</span><span>${s.done}/${s.missions}</span></div>
          ${daily.length ? html`<div class="card">${daily.map((i) => row(i, 'conta para a carta do dia'))}</div>`
            : html`<p class="empty">Nenhum hábito diário hoje. <a href="#/habito/novo">Crie um</a>.</p>`}
          <p class="small muted" style="margin:8px 2px 0">Todos feitos até a virada: ganha uma carta. Faltou um: perde uma.</p>
        </div>
        ${weekly.length ? html`<div><div class="sec">DA SEMANA</div>
          <div class="card">${weekly.map((i) => row(i, `${i.doneThisWeek}/${i.schedule.times} nesta semana`))}</div>
          <p class="small muted" style="margin:8px 2px 0">Meta de todos batida no domingo: carta com mais chance de ser rara.</p></div>` : ''}
      </div>
    </div>${nav('#/')}`,
    actions: {
      async toggle(el) {
        await api.put('checks', { habitId: Number(el.dataset.id), day: s.day, done: el.dataset.done !== 'true' });
        ctx.refresh();
      },
    },
  };
}
