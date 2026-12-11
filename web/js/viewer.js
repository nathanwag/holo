import { html, toString } from './ui.js';
import { TIERS, SHINY } from './cards.js';

// Carta cheia: abre por cima da tela num <dialog> (Esc e o botão fecham; o foco volta sozinho).
// Ultra rara e especial inclinam com o dedo e o brilho holo acompanha.
let dlg;

function tilt(card, glare) {
  if (matchMedia('(prefers-reduced-motion: reduce)').matches) return;
  dlg.onpointermove = (e) => {
    const r = card.getBoundingClientRect();
    const x = Math.max(-0.5, Math.min(0.5, (e.clientX - r.left) / r.width - 0.5));
    const y = Math.max(-0.5, Math.min(0.5, (e.clientY - r.top) / r.height - 0.5));
    card.style.transform = `perspective(800px) rotateY(${x * 22}deg) rotateX(${-y * 22}deg)`;
    glare.style.background = `radial-gradient(circle at ${(x + 0.5) * 100}% ${(y + 0.5) * 100}%, rgba(255,255,255,.5), transparent 45%),
      linear-gradient(${115 + x * 60}deg, transparent 30%, rgba(255,122,217,.22), rgba(122,240,255,.22), rgba(198,244,50,.18), transparent 70%)`;
  };
  dlg.onpointerleave = dlg.onpointerup = () => { card.style.transform = ''; };
}

export function showCard({ id, name, tier }) {
  if (!dlg) {
    dlg = document.createElement('dialog');
    dlg.className = 'viewer';
    dlg.addEventListener('click', (e) => { if (e.target === dlg || e.target.closest('.x')) dlg.close(); });
    document.body.append(dlg);
  }
  const rare = Number(tier) >= SHINY;
  dlg.innerHTML = toString(html`<button type="button" class="x" aria-label="Fechar">✕</button>
    <div class="card3d ${rare ? 'rare' : ''}"><img src="api/cards/${id}/high" alt="${name}" width="245" height="342"><span class="glare" aria-hidden="true"></span></div>
    <p class="meta"><b>${name}</b><small>${TIERS[tier]}${rare ? ' · arraste para inclinar' : ''}</small></p>`);
  dlg.onpointermove = null;
  if (rare) tilt(dlg.querySelector('.card3d'), dlg.querySelector('.glare'));
  dlg.showModal();
}
