import { api } from '../api.js';
import { html, nav, icons, scheduleText } from '../ui.js';

const GRIP = html`<svg aria-hidden="true" width="18" height="18" viewBox="0 0 18 18"><path d="M3 5 H15 M3 9 H15 M3 13 H15" stroke="currentColor" stroke-width="2" stroke-linecap="round"></path></svg>`;

const weekly = (h) => h.current.schedule.kind === 'weekly';

function row(h) {
  return html`<a class="row" href="#/habito?id=${h.id}">
      <span style="flex:1;min-width:0"><span style="display:block;font-weight:600">${h.name}</span>
      <span class="small muted">${scheduleText(h.current.schedule)}</span></span>
      <span class="num" style="font-size:16px;color:${h.streak >= 7 ? 'var(--accent)' : 'var(--text)'}">${h.streak}${weekly(h) ? ' sem' : 'd'}</span></a>`;
}

// No modo Ordenar a linha não é link: arrasta pela alça (ou setas no teclado).
function sortRow(h) {
  return html`<div class="row sort-row" data-id="${h.id}">
      <span style="flex:1;min-width:0"><span style="display:block;font-weight:600">${h.name}</span>
      <span class="small muted">${scheduleText(h.current.schedule)}</span></span>
      <button type="button" class="grip" aria-label="Mover ${h.name}. Use as setas para cima e para baixo." aria-describedby="sort-tip">${GRIP}</button></div>`;
}

function group(title, list, sorting, streakLabel) {
  if (!list.length) return '';
  return html`<div><div class="sec" style="display:flex;justify-content:space-between"><span>${title}</span><span>${sorting ? '' : streakLabel}</span></div>
    <div class="card${sorting ? ' sort-list' : ''}">${list.map(sorting ? sortRow : row)}</div></div>`;
}

// A ordem vale para todas as seções: diários e semanais, nessa sequência.
function saveOrder(root) {
  const ids = [...root.querySelectorAll('.sort-row')].map((el) => Number(el.dataset.id));
  return api.put('habits/order', { ids });
}

function sortable(root, onError) {
  const save = () => saveOrder(root).catch(onError);
  root.querySelectorAll('.sort-list').forEach((list) => {
    list.addEventListener('keydown', (ev) => {
      const grip = ev.target.closest('.grip');
      if (!grip || (ev.key !== 'ArrowUp' && ev.key !== 'ArrowDown')) return;
      ev.preventDefault();
      const item = grip.closest('.sort-row');
      const other = ev.key === 'ArrowUp' ? item.previousElementSibling : item.nextElementSibling;
      if (!other) return;
      if (ev.key === 'ArrowUp') other.before(item); else other.after(item);
      grip.focus();
      save();
    });
    list.addEventListener('pointerdown', (ev) => {
      const grip = ev.target.closest('.grip');
      if (!grip) return;
      ev.preventDefault();
      const item = grip.closest('.sort-row');
      let startY = ev.clientY;
      let moved = false;
      grip.setPointerCapture(ev.pointerId);
      item.classList.add('dragging');
      const move = (e) => {
        const dy = e.clientY - startY;
        const prev = item.previousElementSibling;
        const next = item.nextElementSibling;
        // Passou do meio da vizinha: troca no DOM e compensa o deslocamento.
        if (prev && dy < -prev.offsetHeight / 2) {
          prev.before(item); startY -= prev.offsetHeight; moved = true;
        } else if (next && dy > next.offsetHeight / 2) {
          next.after(item); startY += next.offsetHeight; moved = true;
        }
        item.style.transform = `translateY(${e.clientY - startY}px)`;
      };
      const end = () => {
        grip.removeEventListener('pointermove', move);
        item.classList.remove('dragging');
        item.style.transform = '';
        if (moved) save();
      };
      grip.addEventListener('pointermove', move);
      grip.addEventListener('pointerup', end, { once: true });
      grip.addEventListener('pointercancel', end, { once: true });
    });
  });
}

export async function view(ctx) {
  const list = await api.get('habits');
  const active = list.filter((h) => !h.current.archived);
  const archived = list.filter((h) => h.current.archived);
  const sorting = ctx.params.ordem === '1' && active.length > 1;
  const days = active.filter((h) => !weekly(h));
  const weeks = active.filter(weekly);
  return {
    html: html`<div class="content">
      <div class="head"><h1 class="title">Hábitos</h1>
        <div style="display:flex;gap:8px">
          ${active.length > 1 ? html`<a class="ghost sm" href="${sorting ? '#/habitos' : '#/habitos?ordem=1'}">${sorting ? 'Concluir' : 'Ordenar'}</a>` : ''}
          ${sorting ? '' : html`<a class="btn sm" href="#/habito/novo">${icons.plus}Novo</a>`}</div></div>
      <div class="pad stack">
        ${sorting ? html`<p id="sort-tip" class="small muted" style="margin:0">Arraste pela alça. A tela Hoje segue esta ordem.</p>` : ''}
        ${active.length ? html`${group('Todo dia', days, sorting, 'sequência')}${group('Na semana', weeks, sorting, 'sequência')}`
          : html`<p class="empty">Crie o primeiro hábito: cada dia cumprido vira um pacote de cartas para a coleção.</p>`}
        ${archived.length && !sorting ? html`<div><div class="sec">Arquivados</div><div class="card">${archived.map(row)}</div></div>` : ''}
      </div></div>${nav('#/habitos')}`,
    mount(root) {
      if (sorting) sortable(root, () => ctx.refresh());
    },
  };
}
