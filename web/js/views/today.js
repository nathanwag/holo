import { api } from '../api.js';
import { html, nav } from '../ui.js';
import { cardImg } from '../cards.js';

function goal(s) {
  if (!s.missions) return '';
  const left = s.missions - s.done;
  return left ? `Faltam ${left} para a carta do dia` : 'Dia fechado: carta na virada';
}

function weekLine(i) {
  const left = i.schedule.times - i.doneThisWeek;
  const pct = Math.min(100, Math.round(100 * i.doneThisWeek / i.schedule.times));
  return html`<button type="button" class="wk" data-click="toggle" data-id="${i.habit.id}" data-done="${i.done}" aria-pressed="${i.done}"
      aria-label="${i.done ? 'Desmarcar' : 'Marcar'} ${i.habit.name} hoje, ${i.doneThisWeek} de ${i.schedule.times} na semana">
    <span class="ring" style="--p:${pct}%"><b>${i.doneThisWeek}/${i.schedule.times}</b></span>
    <span style="flex:1">${i.habit.name}<small>${left > 0 ? `mais ${left} até domingo` : 'meta da semana batida'}${i.done ? ' · feito hoje' : ''}</small></span>
  </button>`;
}

export async function view(ctx) {
  const s = await api.get('state');
  const daily = s.items.filter((i) => i.schedule.kind !== 'weekly');
  const weekly = s.items.filter((i) => i.schedule.kind === 'weekly');
  const fan = s.recent.slice(0, 3).reverse();
  return {
    html: html`<div class="content">
      <div class="head"><h1 class="title">Hoje</h1>${s.streak ? html`<span class="pill num">${s.streak} ${s.streak === 1 ? 'dia' : 'dias'}</span>` : ''}</div>
      <div class="pad stack">
        <a class="hero" href="#/album" aria-label="Coleção: ${s.dex} de ${s.dexTotal} na Pokédex, ${s.owned} cartas">
          <div><div class="big-num">${s.dex}</div><small>de ${s.dexTotal} na Pokédex · ${s.owned} ${s.owned === 1 ? 'carta' : 'cartas'}</small>
            ${goal(s) ? html`<small class="goal">${goal(s)}</small>` : ''}</div>
          <div class="fan" aria-hidden="true">${fan.length ? fan.map((c) => cardImg(c, 'low'))
            : html`<span class="slot">1ª carta na virada</span>`}</div>
        </a>
        ${s.unseen.length ? html`<a class="btn" href="#/virada">Abrir ${s.unseen.length === 1 ? 'a virada' : `as ${s.unseen.length} viradas`}</a>` : ''}
        <div><div class="sec">Todo dia</div>
          ${daily.length ? html`<div class="tiles">${daily.map((i) => html`
            <button type="button" class="tile" data-click="toggle" data-id="${i.habit.id}" data-done="${i.done}" aria-pressed="${i.done}"
              aria-label="${i.done ? 'Desmarcar' : 'Marcar'} ${i.habit.name}">${i.habit.name}<small>${i.done ? 'feito' : 'a fazer'}</small></button>`)}</div>`
            : html`<p class="empty">Nenhum hábito diário hoje. <a href="#/habito/novo">Crie um</a>.</p>`}
        </div>
        ${weekly.length ? html`<div><div class="sec">Na semana</div><div class="stack" style="gap:10px">${weekly.map(weekLine)}</div></div>` : ''}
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
