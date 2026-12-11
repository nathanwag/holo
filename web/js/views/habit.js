import { api } from '../api.js';
import { html, top, scheduleText } from '../ui.js';

const MONTHS = ['jan', 'fev', 'mar', 'abr', 'mai', 'jun', 'jul', 'ago', 'set', 'out', 'nov', 'dez'];
const DAYS = ['dom', 'seg', 'ter', 'qua', 'qui', 'sex', 'sáb'];
const STATE = { done: 'feito', missed: 'não feito', open: 'não feito' };
const label = (day) => `${DAYS[new Date(`${day}T12:00`).getDay()]}, ${day.slice(8, 10)}/${day.slice(5, 7)}`;

// Só dia que valia para o hábito e não está no futuro dá para corrigir.
function cell(g) {
  if (!STATE[g.state]) return html`<i class="${g.state}" aria-hidden="true"></i>`;
  return html`<button type="button" class="${g.state} ${picked?.day === g.day ? 'sel' : ''}" data-click="pick" data-day="${g.day}" data-done="${g.state === 'done'}" aria-label="${label(g.day)}: ${STATE[g.state]}"></button>`;
}

let picked = null; // { habit, day, done }: o dia escolhido na grade

export async function view(ctx) {
  const d = await api.get(`habits/${ctx.params.id}`);
  if (picked?.habit !== d.habit.id) picked = null;
  if (picked) picked.done = s0(d, picked.day) === 'done';
  const s = d.stats;
  const weekly = d.current.schedule.kind === 'weekly';
  const months = [];
  for (let w = 0; w < s.grid.length; w += 7) {
    const m = MONTHS[Number(s.grid[w].day.slice(5, 7)) - 1];
    if (months.at(-1) !== m) months.push(m);
  }
  return {
    html: html`${top(d.habit.name, '#/habitos', html`<a href="#/habito/editar?id=${d.habit.id}" style="padding:12px 0">Editar</a>`)}
    <div class="content pad stack" style="padding-top:14px">
      <div class="grid4">
        <div class="card stat"><b style="color:var(--accent)">${s.streak}${weekly ? ' sem' : 'd'}</b><span class="small muted">sequência</span></div>
        <div class="card stat"><b>${s.best}${weekly ? ' sem' : 'd'}</b><span class="small muted">recorde</span></div>
        <div class="card stat"><b>${s.total}</b><span class="small muted">vezes</span></div>
        <div class="card stat"><b>${s.rate < 0 ? '—' : `${s.rate}%`}</b><span class="small muted">feito</span></div>
      </div>
      <div class="card" style="padding:12px">
        <div style="font-size:15px;margin-bottom:8px">Últimas 12 semanas</div>
        <div class="hm" role="group" aria-label="Últimas 12 semanas: ${s.grid.filter((g) => g.state === 'done').length} feitos, ${s.grid.filter((g) => g.state === 'missed').length} falhados. Toque num dia para corrigir.">${s.grid.map(cell)}</div>
        <div class="small muted" style="display:flex;justify-content:space-between;margin-top:6px">${months.map((m) => html`<span>${m}</span>`)}</div>
        <div class="fix" aria-live="polite">${picked ? html`<span>${label(picked.day)} · ${picked.done ? 'feito' : 'não feito'}</span>
          <button type="button" class="btn sm" data-click="fix">${picked.done ? 'Desmarcar' : 'Marcar feito'}</button>`
          : html`<span class="small muted">Esqueceu de marcar? Toque no dia. A coleção não muda.</span>`}</div>
      </div>
      <div class="card" style="padding:2px 12px">
        <div class="row" style="padding:0"><span class="muted" style="flex:1">Frequência</span><span>${scheduleText(d.current.schedule)}</span></div>
        ${d.current.archived ? html`<div class="row" style="padding:0"><span class="muted" style="flex:1">Situação</span><span>arquivado</span></div>` : ''}
      </div>
    </div>`,
    actions: {
      pick(el) {
        picked = { habit: d.habit.id, day: el.dataset.day, done: el.dataset.done === 'true' };
        ctx.refresh();
      },
      async fix() {
        await api.put('checks', { habitId: d.habit.id, day: picked.day, done: !picked.done });
        ctx.refresh();
      },
    },
  };
}

const s0 = (d, day) => d.stats.grid.find((g) => g.day === day)?.state;
