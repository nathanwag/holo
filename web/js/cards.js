import { html } from './ui.js';

// Faixas de raridade do motor (cards.Tier).
export const TIERS = ['comum', 'incomum', 'rara', 'ultra rara', 'especial'];
export const SHINY = 3; // ultra rara ou especial: abre no centro, estrelinha na grade, inclina na carta cheia

// A imagem vem do servidor, que baixa do TCGdex na primeira vez e guarda.
export function cardImg(card, size = 'low', extra = '') {
  return html`<img class="tcg ${extra}" src="api/cards/${card.id}/${size}" alt="${card.name}" width="245" height="342" loading="lazy" decoding="async">`;
}
