import { api } from '../api.js';
import { html, nav, toast } from '../ui.js';

// Web Push só existe em HTTPS e, no iPhone, no app adicionado à tela de início.
const canPush = isSecureContext && 'serviceWorker' in navigator && 'PushManager' in window;

async function currentSub() {
  if (!canPush) return null;
  const reg = await navigator.serviceWorker.getRegistration();
  return reg ? reg.pushManager.getSubscription() : null;
}

function b64url(s) {
  const raw = atob(s.replace(/-/g, '+').replace(/_/g, '/') + '='.repeat((4 - (s.length % 4)) % 4));
  return Uint8Array.from(raw, (c) => c.charCodeAt(0));
}

function pushControls(sub) {
  if (!canPush) return html`<p class="small muted" style="margin:10px 0 0">Para receber, abra o Hábitos pelo endereço https do Tailscale e adicione à tela de início.</p>`;
  if (!sub) return html`<button type="button" class="btn sm" style="margin-top:10px" data-click="pushOn">Ativar neste aparelho</button>`;
  return html`<p class="small muted" style="margin:10px 0 8px">Ativo neste aparelho.</p>
    <div style="display:flex;gap:8px"><button type="button" class="ghost" data-click="pushTest">Enviar teste</button>
    <button type="button" class="ghost" data-click="pushOff">Desativar</button></div>`;
}

export async function view(ctx) {
  const [s, sub] = await Promise.all([api.get('settings'), currentSub()]);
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
        <div><div class="sec">Lembrete</div>
          <div class="card" style="padding:12px">
            <label class="lab" for="lembrete">Horário</label>
            <input id="lembrete" class="inp" type="time" value="${s.remindAt}" data-change="remindAt">
            <p class="small muted" style="margin:6px 0 0">Uma notificação por dia, nesse horário, para marcar os hábitos.</p>
            ${pushControls(sub)}
          </div></div>
        <div><div class="sec">Dados</div>
          <div class="card">
            <a class="row" href="api/backup" download><span style="flex:1"><span style="display:block">Exportar backup</span><span class="small muted">hábitos, histórico e coleção num arquivo .json</span></span><span class="chev" aria-hidden="true">›</span></a>
            <label class="row" style="cursor:pointer"><span style="flex:1"><span style="display:block">Importar backup</span><span class="small muted">substitui tudo o que está aqui</span></span><span class="chev" aria-hidden="true">›</span>
              <input id="importar" class="file" type="file" accept="application/json,.json" data-change="restore"></label>
          </div></div>
        <div class="card small muted" style="padding:12px;line-height:1.6">
          <div style="font-size:15px;color:var(--text);font-weight:700">Hábitos</div>
          <div>Projeto pessoal, sem fins comerciais. Cartas e imagens: TCGdex. Pokémon é marca da Nintendo, Creatures, GAME FREAK e The Pokémon Company.</div>
        </div>
      </div></div>${nav('#/ajustes')}`,
    actions: {
      async dayStart(el) {
        await api.put('settings', { dayStart: el.value });
        toast('Virada salva');
        ctx.refresh();
      },
      async remindAt(el) {
        await api.put('settings', { remindAt: el.value });
        toast('Lembrete salvo');
        ctx.refresh();
      },
      async pushOn() {
        if (await Notification.requestPermission() !== 'granted') {
          toast('Notificações bloqueadas. Libere nos ajustes do aparelho.', { error: true });
          return;
        }
        const reg = await navigator.serviceWorker.ready;
        const { key } = await api.get('push');
        const sub = await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: b64url(key) });
        await api.post('push', sub.toJSON());
        toast('Lembrete ativado');
        ctx.refresh();
      },
      async pushTest() {
        const { sent } = await api.post('push/test');
        toast(sent ? 'Teste enviado' : 'Nenhum aparelho recebeu', { error: !sent });
      },
      async pushOff() {
        const sub = await currentSub();
        if (sub) {
          await api.del('push', { endpoint: sub.endpoint });
          await sub.unsubscribe();
        }
        toast('Lembrete desativado');
        ctx.refresh();
      },
      async restore(el) {
        const file = el.files[0];
        if (!file || !confirm('Importar substitui todos os hábitos, o histórico e a coleção daqui. Continuar?')) return;
        await api.put('backup', JSON.parse(await file.text()));
        toast('Backup importado');
        ctx.go('#/');
      },
    },
  };
}
