import { html } from './ui.js';

// Faixas de raridade do motor (cards.Tier).
export const TIERS = ['comum', 'incomum', 'rara', 'ultra rara', 'especial'];

// A imagem vem do servidor, que baixa do TCGdex na primeira vez e guarda.
export function cardImg(card, size = 'low', width = 120) {
  return html`<img class="tcg" src="api/cards/${card.id}/${size}" alt="${card.name}" style="max-width:${width}px;flex:none" width="${width}" height="${Math.round(width * 1.395)}" loading="lazy" decoding="async">`;
}
