import { api } from '../api.js';
import { html, nav, toast } from '../ui.js';

export async function view(ctx) {
  const s = await api.get('settings');
  return {
    html: html`<div class="content">
      <div class="head"><h1 class="title">Ajustes</h1></div>
      <div class="pad stack">
        <div><div class="sec">Dia</div>
          <div class="card" style="padding:12px">
            <label class="lab" for="virada">Virada do dia</label>
            <input id="virada" class="inp" type="time" value="${s.dayStart}" data-change="dayStart">
            <p class="small muted" style="margin:6px 0 0">Antes desse horário a madrugada ainda conta como o dia anterior. Na virada, o dia que acabou vira carta ganha ou perdida.</p>
          </div></div>
        <div><div class="sec">Dados</div>
          <div class="card">
            <a class="row" href="api/backup" download><span style="flex:1"><span style="display:block">Exportar backup</span><span class="small muted">hábitos, histórico e coleção num arquivo .json</span></span><span class="chev" aria-hidden="true">›</span></a>
            <label class="row" for="importar" style="cursor:pointer"><span style="flex:1"><span style="display:block">Importar backup</span><span class="small muted">substitui tudo o que está aqui</span></span><span class="chev" aria-hidden="true">›</span></label>
            <input id="importar" type="file" accept="application/json,.json" data-change="restore" style="position:absolute;width:1px;height:1px;opacity:0">
            <button type="button" class="row" data-click="reset"><span style="flex:1;color:var(--bad)">Recomeçar a coleção do zero</span><span class="chev" aria-hidden="true">›</span></button>
          </div></div>
        <div class="card small muted" style="padding:12px;line-height:1.6">
          <div style="display:flex;justify-content:space-between"><span style="font-size:15px;color:var(--text);font-weight:700">Rasko</span><span>protótipo</span></div>
          <div>Cartas e imagens: TCGdex. Pokémon é marca da Nintendo, Creatures, GAME FREAK e The Pokémon Company; uso pessoal.</div>
        </div>
      </div></div>${nav('#/ajustes')}`,
    actions: {
      async dayStart(el) {
        await api.put('settings', { dayStart: el.value });
        toast('Virada salva');
        ctx.refresh();
      },
      async restore(el) {
        const file = el.files[0];
        if (!file || !confirm('Importar substitui todos os hábitos, o histórico e a coleção daqui. Continuar?')) return;
        await api.put('backup', JSON.parse(await file.text()));
        toast('Backup importado');
        ctx.go('#/');
      },
      async reset() {
        if (!confirm('Recomeçar a coleção? Todas as cartas somem; hábitos e histórico ficam.')) return;
        await api.del('game');
        ctx.go('#/');
      },
    },
  };
}
