import { api } from '../api.js';
import { html, nav } from '../ui.js';

const SPARK = html`<svg class="spark" width="10" height="10" viewBox="0 0 24 24" aria-hidden="true"><path fill="currentColor" d="M12 0C12 7 17 12 24 12 17 12 12 17 12 24 12 17 7 12 0 12 7 12 12 7 12 0Z"/></svg>`;
const CHECK = html`<svg width="12" height="12" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 12l5 5L20 6" stroke="currentColor" stroke-width="3.4" fill="none" stroke-linecap="round" stroke-linejoin="round"/></svg>`;

// "06:00" -> "6h", "06:30" -> "6h30"
const hour = (hhmm) => { const [h, m] = hhmm.split(':').map(Number); return `${h}h${m ? String(m).padStart(2, '0') : ''}`; };

function goal(s, dayStart) {
  if (!s.missions) return 'Nenhum diário hoje';
  const left = s.missions - s.done;
  if (!left) return `Dia fechado: pacote na virada, às ${hour(dayStart)}`;
  return left === 1 ? 'Falta 1 diário para o pacote' : `Faltam ${left} diários para o pacote`;
}

function daily(i) {
  return html`<button type="button" class="chk" data-click="toggle" data-id="${i.habit.id}" data-done="${i.done}" aria-pressed="${i.done}"
      aria-label="${i.done ? 'Desmarcar' : 'Marcar'} ${i.habit.name}"><span class="nm">${i.habit.name}</span><span class="ck">${i.done ? CHECK : ''}</span></button>`;
}

function weekly(i) {
  const { times } = i.schedule;
  return html`<button type="button" class="chk" data-click="toggle" data-id="${i.habit.id}" data-done="${i.done}" aria-pressed="${i.done}"
      aria-label="${i.done ? 'Desmarcar' : 'Marcar'} ${i.habit.name} hoje, ${i.doneThisWeek} de ${times} na semana">
    <span class="nm">${i.habit.name}${i.done ? html` <small>· hoje ✓</small>` : ''}</span>
    <span class="steps" aria-hidden="true">${Array.from({ length: times }, (_, k) => html`<i class="${k < i.doneThisWeek ? 'f' : ''}"></i>`)}</span>
    <small class="num frac">${i.doneThisWeek}/${times}</small></button>`;
}

export async function view(ctx) {
  const [s, set] = await Promise.all([api.get('state'), api.get('settings')]);
  const days = s.items.filter((i) => i.schedule.kind !== 'weekly');
  const weeks = s.items.filter((i) => i.schedule.kind === 'weekly');
  const closed = s.missions > 0 && s.done === s.missions;
  return {
    html: html`<div class="content">
      <div class="today-top">
        <div class="mc ${closed ? 'closed' : ''}" aria-hidden="true">${closed ? SPARK : ''}<span class="num">${s.missions ? `${s.done}/${s.missions}` : '–'}</span></div>
        <div class="tx"><h1 class="title">Hoje</h1><small>${goal(s, set.dayStart)}</small></div>
        <a class="dex" href="#/album" aria-label="Coleção: ${s.dex} de ${s.dexTotal} na Pokédex${s.streak ? `, ${s.streak} ${s.streak === 1 ? 'dia' : 'dias'} seguidos` : ''}">
          <b class="num">${s.dex}</b>de ${s.dexTotal}${s.streak ? html`<span>${s.streak} ${s.streak === 1 ? 'dia' : 'dias'}</span>` : ''}</a>
      </div>
      ${s.unseen.length ? html`<div class="pad" style="margin-bottom:12px"><a class="btn" href="#/virada">Ver a virada</a></div>` : ''}
      ${!s.items.length ? html`<p class="empty">Nenhum hábito para hoje. <a href="#/habito/novo">Crie um</a>.</p>` : ''}
      ${days.length ? html`<div class="sec list-sec"><span>Todo dia</span><span class="num">${s.done}/${s.missions}</span></div>
        <div class="list">${days.map(daily)}</div>` : ''}
      ${weeks.length ? html`<div class="sec list-sec"><span>Na semana</span></div><div class="list">${weeks.map(weekly)}</div>` : ''}
    </div>${nav('#/')}`,
    actions: {
      async toggle(el) {
        await api.put('checks', { habitId: Number(el.dataset.id), day: s.day, done: el.dataset.done !== 'true' });
        ctx.refresh();
      },
    },
  };
}
