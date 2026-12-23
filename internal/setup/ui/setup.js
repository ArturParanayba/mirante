'use strict';
/* Página de configuração do Mirante: fala só com o próprio computador, com a chave do link. */
const $ = id => document.getElementById(id);
const esc = s => String(s == null ? '' : s).replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const KEY = (location.hash.match(/k=([a-z0-9]+)/) || [])[1] || sessionStorage.getItem('mirante.setup') || '';
if (KEY) { sessionStorage.setItem('mirante.setup', KEY); history.replaceState(null, '', location.pathname); }

async function api(method, path, body) {
  const r = await fetch('api/' + path, { method, headers: { 'X-Setup-Key': KEY, 'Content-Type': 'application/json' }, body: body === undefined ? undefined : JSON.stringify(body) });
  let d = null; try { d = await r.json(); } catch (e) { /* vazio */ }
  if (!r.ok) throw new Error((d && d.error) || 'erro ' + r.status);
  return d;
}
let toastT;
function toast(m) { const t = $('toast'); t.textContent = m; t.hidden = false; clearTimeout(toastT); toastT = setTimeout(() => { t.hidden = true; }, 4200); }
// runs an action from a button: shows errors next to it and reloads the status after
async function act(btn, f, okMsg, reload = true) {
  const err = btn.closest('.card, main').querySelector('.err');
  if (err) err.textContent = '';
  btn.disabled = true;
  try { const r = await f(); if (r && r.note) toast(r.note); else if (okMsg) toast(okMsg); if (reload) await load(); return r; }
  catch (e) { if (err) err.textContent = e.message; else toast(e.message); }
  finally { btn.disabled = false; }
}

let S = null, cur = '', flow = '';
const SECTIONS = [
  ['inicio', 'Começar', null],
  ['conexao', 'Conexão', 'SERVIDOR'], ['tablets', 'Tablets', 'SERVIDOR'], ['layout', 'Tela do tablet', 'SERVIDOR'], ['computadores', 'Computadores', 'SERVIDOR'],
  ['agendas', 'Agendas', 'SERVIDOR'], ['trello', 'Trello', 'SERVIDOR'], ['clima', 'Clima', 'SERVIDOR'], ['sites', 'Sites vigiados', 'SERVIDOR'],
  ['servico', 'Serviço do servidor', 'SERVIDOR'],
  ['coletor', 'Coletor', 'ESTE COMPUTADOR'], ['deck', 'Botões do deck', 'ESTE COMPUTADOR'], ['ias', 'Ferramentas de IA', 'ESTE COMPUTADOR'],
  ['permissoes', 'Permissões do Mac', 'ESTE COMPUTADOR'], ['assinatura', 'Assinatura do Mac', 'ESTE COMPUTADOR'],
  ['versao', 'Versão e atualização', 'ESTE COMPUTADOR']
];
let UPD = null;
function visible(id) {
  const sv = !!S.server, mac = S.os === 'darwin';
  if (id === 'inicio') return true;
  if (['conexao', 'servico'].includes(id)) return sv || flow === 'solo' || flow === 'server';
  if (['tablets', 'layout', 'computadores', 'agendas', 'trello', 'clima', 'sites'].includes(id)) return sv;
  if (['permissoes', 'assinatura'].includes(id)) return mac;
  return true;
}
function dot(id) {
  const sv = S.server || {}, ag = S.agent;
  switch (id) {
    case 'conexao': return sv.publicUrl ? 'ok' : sv.mode === 'antigo' ? 'ok' : '';
    case 'tablets': return (sv.devices || []).length ? 'ok' : '';
    case 'computadores': return (sv.agents || []).length ? 'ok' : '';
    case 'agendas': return (sv.calendars || []).length ? 'ok' : '';
    case 'trello': return sv.trello && sv.trello.board ? 'ok' : sv.trello && sv.trello.keys ? 'warn' : '';
    case 'clima': return sv.weather ? 'ok' : '';
    case 'sites': return (sv.checks || []).length ? 'ok' : '';
    case 'servico': return S.serverService && S.serverService.running ? 'ok' : S.serverService && S.serverService.installed ? 'bad' : '';
    case 'coletor': return ag.joined ? (ag.online ? 'ok' : 'bad') : '';
    case 'deck': return (ag.deck || []).length ? 'ok' : '';
    case 'ias': return ag.hooks.some(h => h.installed) ? (ag.hooks.some(h => h.installed && !h.current) ? 'warn' : 'ok') : '';
    case 'permissoes': { const p = ag.perms; return !p ? '' : p.accessibility === 'ok' ? 'ok' : p.accessibility === 'denied' ? 'bad' : 'warn'; }
    case 'assinatura': return ag.sign.signed ? 'ok' : 'warn';
    case 'versao': return !UPD ? '' : UPD.state === 'new' ? 'warn' : UPD.state === 'error' ? '' : 'ok';
  }
  return '';
}
function nav() {
  let g = null, h = '';
  for (const [id, name, group] of SECTIONS) {
    if (!visible(id)) continue;
    if (group !== g) { g = group; if (g) h += `<h6>${g}</h6>`; }
    h += `<button class="${id === cur ? 'on' : ''}" data-go="${id}"><i class="${dot(id)}"></i>${name}</button>`;
  }
  $('nav').innerHTML = h;
}
async function load() {
  S = await api('GET', 'status');
  $('sub').textContent = `${S.host} · Mirante ${S.version}`;
  if (!cur) cur = S.server || S.agent.joined ? (S.server ? 'conexao' : 'coletor') : 'inicio';
  nav(); await show(cur, true);
  if (!UPD) api('GET', 'update').then(u => { UPD = u; nav(); }).catch(() => {});
}
let seq = 0;
async function show(id, keep) {
  cur = id; nav();
  const m = $('main'), my = ++seq;
  m.classList.toggle('wide', id === 'layout');
  if (!keep) m.innerHTML = '<p class="lead">Carregando…</p>';
  const html = await VIEWS[id]();
  if (my !== seq) return;                                   // another screen was chosen meanwhile
  m.innerHTML = html;
  m.scrollTop = 0;
}

/* ---------- telas ---------- */
const pill = (cls, t) => `<span class="pill ${cls}">${esc(t)}</span>`;
const VIEWS = {
  inicio: async () => `<h2>Como você vai usar o Mirante?</h2><p class="lead">O Mirante tem um servidor (que o tablet abre) e um coletor em cada computador (que manda sessões, limites e métricas). Escolha o seu caso.</p>
    <div class="roles">
      <button class="role" data-role="solo"><b>Só tenho este computador</b><span>Servidor e coletor aqui. O tablet abre o painel deste computador.</span></button>
      <button class="role" data-role="server"><b>Este é o servidor</b><span>Um computador sempre ligado. Os outros se ligam a ele com um convite.</span></button>
      <button class="role" data-role="join"><b>Ligar a um servidor</b><span>Já existe um servidor: cole o código de convite que ele gerou.</span></button>
    </div>
    ${S.server || S.agent.joined ? `<p class="note" style="margin-top:18px">Este computador já está configurado: use o menu ao lado para mudar o que quiser.</p>` : ''}`,

  conexao: async () => {
    const n = await api('GET', 'network'), ts = n.tailscale, lan = n.lan, sv = S.server || {};
    const tsState = !ts.installed ? pill('bad', 'não instalado') : !ts.running ? pill('warn', 'desligado') : !ts.https ? pill('warn', 'HTTPS desligado') : pill('ok', ts.dnsName);
    return `<h2>Conexão</h2><p class="lead">Como o tablet e os outros computadores chegam a este servidor.${sv.publicUrl ? ` Hoje: <a href="${esc(sv.publicUrl)}" target="_blank" rel="noopener">${esc(sv.publicUrl)}</a>.` : sv.mode === 'antigo' ? ' Hoje: configurado à mão (Tailscale), antes desta página.' : ''}</p>
    <div class="card"><h3 style="margin-top:0">Tailscale (recomendado) ${tsState}</h3>
      <p class="note">Funciona de qualquer lugar, cifrado, sem abrir nada na internet. Precisa do app do Tailscale neste computador e no tablet, na mesma conta.</p>
      ${!ts.installed ? `<p>Instale em <a href="https://tailscale.com/download" target="_blank" rel="noopener">tailscale.com/download</a>, entre na sua conta e volte aqui.</p>` :
        !ts.running ? '<p>Abra o Tailscale e entre na sua conta.</p>' :
        !ts.https ? '<p>No painel do Tailscale (login.tailscale.com), em <b>DNS</b>, ligue <b>HTTPS Certificates</b>.</p>' : ''}
      <div class="row"><label class="n">Porta<select id="tsport"><option value="443"${ts.ourPort === '8443' ? '' : ' selected'}>443 (padrão)</option><option value="8443"${ts.ourPort === '8443' ? ' selected' : ''}>8443 (se a 443 já é usada)</option></select></label>
      <button class="btn go n" data-net="tailscale"${ts.installed && ts.running && ts.https ? '' : ' disabled'}>Usar o Tailscale</button></div>
      ${ts.userspace ? '<p class="note">O Tailscale deste computador roda em modo userspace: o coletor usa o proxy dele sozinho.</p>' : ''}
      <p class="err"></p></div>
    ${ts.running && ts.ourPort ? `<div class="card"><h3 style="margin-top:0">Acesso pela internet, sem VPN ${ts.funnel ? pill('warn', 'aberto na internet') : pill('', 'só no Tailscale')}</h3>
      <p class="note">Com o <b>Funnel</b> do Tailscale, o mesmo endereço (<code>https://${esc(ts.dnsName)}${ts.ourPort === '443' ? '' : ':' + esc(ts.ourPort)}</code>) abre de qualquer lugar, num tablet sem o app do Tailscale. Os computadores também podem se conectar por ele.</p>
      <ul class="note" style="margin:8px 0 0 18px;padding:0">
        <li>Quem não tem um tablet pareado só vê a tela de pareamento: nada do painel, nenhum comando.</li>
        <li>Os códigos de pareamento valem 10 minutos e uma vez só, com no máximo 5 tentativas por minuto.</li>
        <li>Um tablet perdido sai na tela <b>Tablets</b> (Remover) e perde o acesso em segundos.</li>
        <li>Qualquer pessoa consegue ver que existe um Mirante nesse endereço.</li></ul>
      ${ts.ourPort === '443' || ts.ourPort === '8443' || ts.ourPort === '10000' ? '' : '<p class="warn">O Funnel só funciona nas portas 443, 8443 e 10000: escolha uma delas acima e toque em Usar o Tailscale.</p>'}
      <p class="note">Na primeira vez, o Tailscale pode pedir para liberar o Funnel na sua conta: a página mostra o link.</p>
      <label style="color:var(--ink)"><input type="checkbox" id="netro"${sv.internetReadOnly ? ' checked' : ''}>Pela internet, só ver o painel: responder autorizações, acionar botões e mexer na tela só pelo Tailscale ou em casa</label>
      <p class="note">Tablets novos só pareiam pela internet com um código gerado para isso (tela Tablets).</p>
      <div class="row" style="margin-top:10px">${ts.funnel ? '<button class="btn red n" data-funnel="off">Fechar para a internet</button>' : '<button class="btn go n" data-funnel="on">Abrir para a internet</button>'}</div>
      <p class="err"></p></div>` : ''}
    <div class="card"><h3 style="margin-top:0">Só na rede de casa</h3>
      <p class="note">Sem VPN e sem cadastro, mas o tablet e os computadores precisam estar no mesmo Wi-Fi. Fora de casa não conecta. Vale reservar o endereço deste computador no roteador, para ele não mudar.</p>
      ${lan.ips && lan.ips.length ? `<div class="row"><label>Endereço deste computador<select id="lanip">${lan.ips.map(ip => `<option>${esc(ip)}</option>`).join('')}</select></label>
        <label>O tablet abre por<select id="lanname">${lan.host ? `<option value="host">${esc(lan.host)} (o nome segue o computador)</option>` : ''}<option value="ip">o endereço IP</option></select></label></div>
        <label style="color:var(--ink)"><input type="checkbox" id="lantls" checked>Usar HTTPS (recomendado)</label>
        <p class="note">Com HTTPS o tráfego é cifrado e a tela do tablet fica acesa sozinha; o tablet instala um certificado deste computador uma vez (a tela Tablets mostra como). Sem HTTPS, desligue o bloqueio automático do tablet nos ajustes dele.</p>
        <button class="btn go" data-net="lan">Usar a rede de casa</button>` : '<p class="warn">Não achei um endereço da rede de casa neste computador.</p>'}
      <p class="err"></p></div>`;
  },

  versao: async () => {
    const u = UPD = await api('GET', 'update'); nav();
    const st = { new: pill('warn', 'nova versão: ' + u.latest), current: pill('ok', 'em dia'), ahead: pill('ok', 'à frente da publicada'), dev: pill('', 'versão de desenvolvimento'), error: pill('bad', 'sem resposta do GitHub') }[u.state];
    return `<h2>Versão e atualização</h2><p class="lead">Este computador roda o Mirante <b>${esc(u.current)}</b>. A atualização baixa a versão publicada no GitHub, confere a soma SHA-256, troca o programa${S.os === 'darwin' ? ', assina com o certificado Mirante Local quando este Mac tem um (assim as permissões continuam valendo)' : ''} e reinicia o servidor e o coletor deste computador.</p>
    <div class="card"><h3 style="margin-top:0">Versão publicada ${st}</h3>
      ${u.err ? `<p class="warn">${esc(u.err)}</p>` : `<p class="note">${esc(u.latest)}${u.date ? ' · ' + esc(u.date) : ''} · <a href="${esc(u.url)}" target="_blank" rel="noopener">ver no GitHub</a></p>`}
      ${u.notes ? `<pre class="relnotes">${esc(u.notes)}</pre>` : ''}
      ${!u.writable ? `<p class="warn">Sem permissão para trocar ${esc(u.path)}: atualize pelo terminal (curl … install.sh | sh).</p>` : ''}
      <div class="row" style="margin-top:10px">${u.latest && u.writable ? `<button class="btn n ${u.state === 'new' ? 'go' : ''}" id="updbtn" data-tag="${esc(u.latest)}">${u.state === 'new' ? 'Atualizar para ' + esc(u.latest) : 'Instalar ' + esc(u.latest) + ' mesmo assim'}</button>` : ''}
        ${u.prev ? `<button class="btn n" id="rollbtn">Voltar para ${esc(u.prev)}</button>` : ''}</div>
      <p class="note">Outros computadores atualizam pela página de configuração de cada um. O tablet recarrega sozinho.</p><p class="err"></p></div>`;
  },

  tablets: async () => {
    const sv = S.server;
    return `<h2>Tablets</h2><p class="lead">iPad ou tablet Android. Gere um código e aponte a câmera do tablet para o QR code.</p>
    <div class="card"><div class="row"><button class="btn go n" id="pairbtn">Parear tablet</button>
      ${sv.mode === 'tailscale' || sv.mode === 'antigo' ? '<label class="n" style="color:var(--ink);margin:0"><input type="checkbox" id="pairnet">Este tablet vai parear pela internet (sem o app do Tailscale)</label>' : ''}</div><div id="pairout"></div><p class="err"></p></div>
    <h3>Pareados</h3><div class="list">${(sv.devices || []).length ? sv.devices.map(d => `<div class="item"><span class="grow">${esc(d.name)}</span><small>desde ${new Date(d.createdAt).toLocaleDateString('pt-BR')} · visto ${new Date(d.seenAt).toLocaleString('pt-BR')}</small>${d.id ? `<button class="btn red n" data-rmdev="${esc(d.id)}" data-name="${esc(d.name)}">Remover</button>` : ''}</div>`).join('') : '<p class="note">Nenhum ainda.</p>'}</div>`;
  },

  computadores: async () => {
    const sv = S.server;
    return `<h2>Computadores</h2><p class="lead">Cada computador manda as sessões de IA, os limites e as métricas. Para ligar outro computador, gere um convite.</p>
    <div class="list">${(sv.agents || []).map(a => `<div class="item"><span class="grow">${esc(a.name)} <small>${esc(a.id)}</small></span><button class="btn red" data-rmagent="${esc(a.id)}">Remover</button></div>`).join('') || '<p class="note">Nenhum ainda.</p>'}</div>
    <div class="card"><h3 style="margin-top:0">Convidar computador</h3><div class="row"><label>Nome do computador<input id="invname" placeholder="MacBook do trabalho" maxlength="40"></label><button class="btn go n" id="invbtn">Gerar convite</button></div>
      <div id="invout"></div><p class="err"></p></div>`;
  },

  agendas: async () => {
    const sv = S.server;
    return `<h2>Agendas</h2><p class="lead">Qualquer agenda com endereço iCal. No Google Agenda: Configurações → a agenda → Integrar agenda → <b>Endereço secreto no formato iCal</b>. O endereço é uma senha: ele fica só neste computador.</p>
    <div class="list">${(sv.calendars || []).map(c => `<div class="item"><i class="sw" style="background:${esc(c.color)}"></i><span class="grow">${esc(c.name)}</span><button class="btn red" data-rmcal="${esc(c.name)}">Remover</button></div>`).join('') || '<p class="note">Nenhuma ainda.</p>'}</div>
    <div class="card"><div class="row"><label>Nome<input id="calname" placeholder="Trabalho" maxlength="30"></label><label class="n">Cor<input type="color" id="calcolor" value="#60a5fa" style="width:56px;height:40px;padding:3px"></label></div>
      <label>Endereço secreto (iCal)<input id="calurl" type="password" placeholder="https://calendar.google.com/calendar/ical/…/basic.ics" autocomplete="off"></label>
      <button class="btn go" id="caladd" style="margin-top:12px">Adicionar agenda</button><p class="err"></p></div>`;
  },

  trello: async () => {
    const t = (S.server || {}).trello;
    let boards = '';
    if (t && t.keys) {
      try { const bs = await api('GET', 'trello/boards'); boards = `<label>Quadro<select id="tboard"><option value="">escolha…</option>${bs.map(b => `<option value="${esc(b.id)}"${b.id === t.board ? ' selected' : ''}>${esc(b.name)}</option>`).join('')}</select></label><div id="tlists"></div>`; }
      catch (e) { boards = `<p class="err">${esc(e.message)}</p>`; }
    }
    return `<h2>Trello</h2><p class="lead">O quadro de tarefas do tablet. Crie uma chave em <a href="https://trello.com/power-ups/admin" target="_blank" rel="noopener">trello.com/power-ups/admin</a> (um Power-Up novo → API key) e gere o token pelo link "Token" ao lado da chave.</p>
    <div class="card"><h3 style="margin-top:0">Chave e token ${t && t.keys ? pill('ok', 'guardados') : ''}</h3>
      <div class="row"><label>API key<input id="tkey" autocomplete="off" placeholder="32 letras e números"></label><label>Token<input id="ttok" type="password" autocomplete="off"></label><button class="btn go n" id="tsave">Guardar</button></div><p class="err"></p></div>
    ${t && t.keys ? `<div class="card"><h3 style="margin-top:0">Quadro e colunas</h3>${boards}<p class="err"></p></div><button class="btn red" id="trm">Desligar o Trello</button>` : ''}`;
  },

  clima: async () => {
    const sv = S.server;
    return `<h2>Clima</h2><p class="lead">A previsão aparece embaixo da data (Open-Meteo, sem cadastro).${sv.weather ? ` Hoje: <b>${esc(sv.weather)}</b>.` : ''}</p>
    <div class="card"><div class="row"><label>Cidade<input id="wq" placeholder="Brasília"></label><button class="btn go n" id="wsearch">Procurar</button></div><div id="wres" class="list"></div><p class="err"></p></div>
    ${sv.weather ? '<button class="btn red" id="wrm">Tirar o clima</button>' : ''}`;
  },

  layout: async () => {
    if (!LE) { const d = await api('GET', 'layout'); LE = d.layout; LCAT = d.catalog; LTPL = d.templates; LPAGE = 0; LDIRTY = false; }
    return layoutView();
  },

  sites: async () => {
    const sv = S.server;
    return `<h2>Sites vigiados</h2><p class="lead">O servidor abre cada endereço a cada minuto: verde enquanto responde, amarelo numa falha, vermelho em duas seguidas.</p>
    <div class="list">${(sv.checks || []).map(c => `<div class="item"><span class="grow">${esc(c.name)} <small>${esc(c.url)}${c.expect ? ' · espera ' + esc(c.expect) : ''}</small></span><button class="btn red" data-rmcheck="${esc(c.name)}">Remover</button></div>`).join('') || '<p class="note">Nenhum ainda.</p>'}</div>
    <div class="card"><div class="row"><label>Nome<input id="ckname" maxlength="30" placeholder="site"></label><label>Endereço<input id="ckurl" placeholder="https://"></label></div>
      <label>Texto esperado na resposta (opcional)<input id="ckexp" placeholder='"status":"ok"'></label><button class="btn go" id="ckadd" style="margin-top:12px">Adicionar</button><p class="err"></p></div>`;
  },

  servico: async () => {
    const s = S.serverService || { installed: false, running: false };
    return `<h2>Serviço do servidor</h2><p class="lead">O servidor roda em segundo plano e volta sozinho quando o computador liga.</p>
    <div class="card"><p>${s.running ? pill('ok', 'rodando') : s.installed ? pill('bad', 'parado') : pill('', 'não instalado')}</p>
      <button class="btn go" data-svc="server">${s.installed ? 'Reinstalar e reiniciar' : 'Instalar e ligar'}</button>
      ${s.linger === false ? '<p class="note">No Linux, para o servidor rodar mesmo sem você logado, rode uma vez no terminal: <code>sudo loginctl enable-linger $USER</code></p>' : ''}<p class="err"></p></div>`;
  },

  coletor: async () => {
    const a = S.agent;
    return `<h2>Coletor deste computador</h2><p class="lead">Manda ao servidor as sessões de IA, os limites, as métricas e os serviços deste computador, e executa os botões do deck.</p>
    <div class="card"><h3 style="margin-top:0">Servidor ${a.joined ? (a.online ? pill('ok', 'conectado') : pill('bad', 'sem resposta')) : pill('', 'não ligado')}</h3>
      ${a.joined ? `<p class="note">${esc(a.server)}</p>` : ''}
      <label>Código de convite (gerado na página de configuração do servidor)<textarea id="invcode" placeholder="mirante1.…"></textarea></label>
      <button class="btn go" id="joinbtn" style="margin-top:10px">${a.joined ? 'Ligar a outro servidor' : 'Ligar'}</button><p class="err"></p></div>
    <div class="card"><h3 style="margin-top:0">Serviços mostrados no tablet</h3>
      <label style="color:var(--ink)"><input type="checkbox" id="cdocker"${a.docker === false ? '' : ' checked'}>Containers do Docker (quando o Docker está instalado)</label>
      <label style="color:var(--ink)"><input type="checkbox" id="cgh"${a.github ? ' checked' : ''}>GitHub: PRs para revisar, meus PRs, issues e notificações (para os widgets do GitHub; usa o <code>gh</code> deste computador, só leitura)</label>
      <label style="color:var(--ink)"><input type="checkbox" id="cmusic"${a.music ? ' checked' : ''}>Música tocando: o que toca no Spotify ou no Música (só no Mac; na primeira vez o Mac pede permissão de Automação)</label>
      <label style="color:var(--ink)"><input type="checkbox" id="cbat"${a.batteries === false ? '' : ' checked'}>Bateria dos periféricos sem fio ligados a este computador (mouse, teclado, fone…; não pede permissão)</label>
      <label>Repositórios do GitHub Actions (um por linha, dono/nome; usa o <code>gh</code> deste computador)<textarea id="cci">${esc((a.ci || []).join('\n'))}</textarea></label>
      <div class="row" style="margin-top:10px"><button class="btn n" id="ghload">Ver meus repositórios</button><button class="btn go n" id="csave">Salvar</button></div><div id="ghlist" class="list"></div><p class="err"></p></div>
    <div class="card"><h3 style="margin-top:0">Serviço do coletor ${a.service.running ? pill('ok', 'rodando') : a.service.installed ? pill('bad', 'parado') : pill('', 'não instalado')}</h3>
      <button class="btn" data-svc="agent">${a.service.installed ? 'Reinstalar e reiniciar' : 'Instalar e ligar'}</button><p class="err"></p></div>`;
  },

  deck: async () => {
    const d = S.agent.deck || [];
    return `<h2>Botões do deck</h2><p class="lead">Os atalhos do tablet para este computador: abrir um app, abrir um endereço, apertar um atalho de teclado ou controlar a música. Botões de comando só podem ser escritos à mão no <code>agent.json</code>: aqui eles aparecem, mas só mudam nome, ícone, cor e aba.</p>
    <div class="list deck" id="decklist">${d.map(btnRow).join('')}</div>
    <div class="row"><button class="btn n" id="deckadd">Novo botão</button><button class="btn go n" id="decksave">Salvar botões</button></div><p class="err"></p>
    <p class="note">Ícones: nomes do <a href="https://lucide.dev/icons" target="_blank" rel="noopener">Lucide</a> (terminal, code, globe, music…). Atalhos: <code>cmd+shift+4</code>, <code>ctrl+alt+t</code>.</p>`;
  },

  ias: async () => {
    const hs = S.agent.hooks;
    return `<h2>Ferramentas de IA</h2><p class="lead">O Mirante lê as sessões do Claude Code e do Codex sozinho. Os ganchos levam ao tablet os pedidos de autorização (Claude Code e Codex) e as sessões das outras ferramentas. Antes de gravar, você vê exatamente o que muda no arquivo; uma cópia do arquivo anterior fica ao lado (.mirante-bak).</p>
    ${hs.map(h => `<div class="card" data-tool="${esc(h.id)}"><h3 style="margin-top:0">${esc(h.name)} ${h.installed ? (h.current ? pill('ok', 'instalado') : pill('warn', 'aponta para outro mirante')) : h.present ? pill('', 'não instalado') : pill('', 'ferramenta não encontrada')} ${h.approvals ? pill('ok', 'autorizações no tablet') : ''}</h3>
      <p class="note">${esc(h.note)}<br><code>${esc(h.file)}</code></p>
      <div class="row"><button class="btn n" data-hook="${esc(h.id)}" data-on="1">${h.installed && !h.current ? 'Atualizar' : 'Ver mudança para instalar'}</button>${h.installed ? `<button class="btn red n" data-hook="${esc(h.id)}" data-on="0">Ver mudança para remover</button>` : ''}</div>
      <div class="hookout"></div><p class="err"></p></div>`).join('')}`;
  },

  permissoes: async () => {
    const p = S.agent.perms, path = S.agent.sign.path;
    const st = v => v === 'ok' ? pill('ok', 'permitido') : v === 'denied' ? pill('bad', 'negado') : pill('warn', 'não verificado');
    return `<h2>Permissões do Mac</h2><p class="lead">O coletor precisa de duas permissões em Ajustes do Sistema → Privacidade e Segurança. Quem verifica é o próprio coletor, quando liga.</p>
    <div class="card"><h3 style="margin-top:0">Acessibilidade ${st(p && p.accessibility)}</h3>
      <p class="note">Para os atalhos de teclado do deck e o Zoom. Clique em <b>+</b> e escolha <code>${esc(path)}</code> (no seletor, <b>Cmd+Shift+G</b> e cole o caminho). Se ele já estiver na lista e ainda assim aparecer negado, remova (−) e adicione de novo.</p>
      <button class="btn" data-pane="accessibility">Abrir Acessibilidade</button></div>
    <div class="card"><h3 style="margin-top:0">Automação</h3>
      <p class="note">Para ler o microfone do Meet (Chrome) e trazer a janela de uma sessão (iTerm ou Terminal). O Mac pergunta "mirante quer controlar…" na primeira vez: clique em <b>Permitir</b>.</p>
      ${p && Object.keys(p.automation || {}).length ? `<div class="list">${Object.entries(p.automation).map(([k, v]) => `<div class="item"><span class="grow">${esc(k)}</span>${st(v)}</div>`).join('')}</div>` : '<p class="note">Nenhum desses apps estava aberto na última verificação.</p>'}
      <button class="btn" data-pane="automation">Abrir Automação</button></div>
    <div class="row"><button class="btn go n" id="permcheck">Verificar de novo</button>${p ? `<span class="note">Última verificação: ${new Date(p.at).toLocaleString('pt-BR')}</span>` : ''}</div><p class="err"></p>`;
  },

  assinatura: async () => {
    const s = S.agent.sign;
    return `<h2>Assinatura do Mac</h2><p class="lead">O macOS amarra as permissões à assinatura do programa. Assinando todas as versões com o mesmo certificado ("Mirante Local", criado nas Chaves deste Mac), as permissões continuam valendo depois de cada atualização.</p>
    <div class="card"><p>${s.signed ? pill('ok', 'assinado com Mirante Local') : s.identity ? pill('warn', 'certificado existe, binário sem assinatura') : pill('warn', 'sem certificado')}</p>
      <p class="note"><code>${esc(s.path)}</code></p>
      ${s.signed ? '' : '<button class="btn go" id="signbtn">Criar o certificado e assinar</button><p class="note">Depois da primeira assinatura, conceda as permissões do Mac uma última vez.</p>'}<p class="err"></p></div>`;
  }
};

/* ---------- deck ---------- */
const KINDS = [['app', 'Abrir app'], ['url', 'Abrir endereço'], ['keys', 'Atalho de teclado'], ['media', 'Música e volume']];
const TABS = [['fav', 'Favoritos'], ['apps', 'Apps'], ['proj', 'Projetos'], ['media', 'Mídia'], ['sys', 'Sistema']];
const MEDIA = [['playpause', 'Tocar/pausar'], ['next', 'Próxima'], ['prev', 'Anterior'], ['volup', 'Volume +'], ['voldown', 'Volume −'], ['mute', 'Mudo']];
const opts = (arr, v) => arr.map(([k, n]) => `<option value="${k}"${k === v ? ' selected' : ''}>${n}</option>`).join('');
function btnRow(b) {
  const cmd = b.kind === 'cmd';
  const val = b.kind === 'app' ? b.app : b.kind === 'url' ? b.url : b.kind === 'keys' ? b.keys : '';
  return `<div class="item" data-id="${esc(b.id)}" data-kind="${esc(b.kind)}">
    <input data-f="label" value="${esc(b.label)}" placeholder="Nome" maxlength="30">
    <select data-f="tab">${opts(TABS, b.tab || 'fav')}</select>
    ${cmd ? '<span class="pill">comando (agent.json)</span>' : `<select data-f="kind">${opts(KINDS, b.kind)}</select>
    ${b.kind === 'media' ? `<select data-f="media">${opts(MEDIA, b.media)}</select>` : `<input data-f="value" value="${esc(val)}" placeholder="${b.kind === 'url' ? 'https://' : b.kind === 'keys' ? 'cmd+shift+4' : 'Nome do app'}">`}`}
    <input data-f="icon" value="${esc(b.icon || '')}" placeholder="ícone" style="max-width:120px">
    <input data-f="color" type="color" value="${esc(b.color || '#94a3b8')}" style="max-width:48px;padding:2px">
    <button class="btn red" data-rmbtn>×</button></div>`;
}
function readDeck() {
  return [...document.querySelectorAll('#decklist .item')].map(el => {
    const g = f => { const x = el.querySelector(`[data-f="${f}"]`); return x ? x.value.trim() : ''; };
    const kind = el.dataset.kind === 'cmd' ? 'cmd' : g('kind');
    const b = { id: el.dataset.id, tab: g('tab'), label: g('label'), icon: g('icon'), color: g('color'), kind };
    if (kind === 'app') b.app = g('value'); if (kind === 'url') b.url = g('value'); if (kind === 'keys') b.keys = g('value'); if (kind === 'media') b.media = g('media');
    return b;
  });
}

/* ---------- ações ---------- */
document.addEventListener('change', e => {
  const t = e.target;
  if (t.matches('#decklist [data-f="kind"]')) {               // trocar o tipo redesenha a linha
    const row = t.closest('.item'), b = readDeck().find(x => x.id === row.dataset.id); b.kind = t.value; row.dataset.kind = t.value;
    row.outerHTML = btnRow(b);
  }
  if (t.id === 'tboard' && t.value) loadLists(t.value);
  if (t.id === 'netro') act(t, () => api('POST', 'internet', { readOnly: t.checked }), t.checked ? 'Pela internet: só ver' : 'Pela internet: tudo liberado');
});
async function loadLists(board) {
  const box = $('tlists'), t = S.server.trello || {};
  box.innerHTML = '<p class="note">Carregando colunas…</p>';
  try {
    const ls = await api('GET', 'trello/lists?board=' + encodeURIComponent(board));
    const sel = (id, v, none) => `<select id="${id}">${none ? `<option value="">${none}</option>` : ''}${ls.map(l => `<option${l === v ? ' selected' : ''}>${esc(l)}</option>`).join('')}</select>`;
    const cols = t.board === board && t.columns && t.columns.length ? t.columns : ls.slice(0, 3);
    box.innerHTML = `<div class="row"><label>Coluna 1${sel('tc1', cols[0])}</label><label>Coluna 2${sel('tc2', cols[1])}</label><label>Coluna 3${sel('tc3', cols[2])}</label></div>
      <label>Coluna das tarefas feitas (fica fora das contas)${sel('tdone', t.board === board ? t.done : '', '(nenhuma)')}</label><button class="btn go" id="tboardsave" style="margin-top:12px">Salvar quadro</button>`;
  } catch (e) { box.innerHTML = `<p class="err">${esc(e.message)}</p>`; }
}

document.addEventListener('click', async e => {
  const b = e.target.closest('button'); if (!b) return;
  const d = b.dataset;
  if (d.go) return show(d.go);
  if (b.id === 'done') { await api('POST', 'done').catch(() => {}); document.body.innerHTML = '<main><h2>Pronto.</h2><p class="lead">A página de configuração foi fechada. Para abrir de novo: <code>mirante setup</code>.</p></main>'; return; }
  if (d.role) { flow = d.role; return show(flow === 'join' ? 'coletor' : 'conexao'); }
  if (d.funnel) {
    if (d.funnel === 'on' && !confirm('Abrir o painel para a internet? Só tablets pareados verão alguma coisa.')) return;
    return act(b, () => api('POST', 'tailscale/funnel', { on: d.funnel === 'on' }), d.funnel === 'on' ? 'Aberto para a internet' : 'Fechado: só pelo Tailscale').then(() => show('conexao'));
  }
  if (d.rmdev) {
    if (!confirm(`Remover ${d.name}? Ele perde o acesso em segundos e precisa parear de novo.`)) return;
    return act(b, () => api('POST', 'devices/remove', { id: d.rmdev }), 'Tablet removido').then(() => show('tablets'));
  }
  if (b.id === 'updbtn') {
    if (!confirm(`Instalar o Mirante ${d.tag} neste computador? O servidor e o coletor daqui reiniciam.`)) return;
    b.textContent = 'Baixando…';
    const r = await act(b, () => api('POST', 'update', { tag: d.tag }), '', false);
    if (r && r.ok) { $('main').innerHTML = `<h2>Atualizado</h2><p class="lead">Agora este computador roda o Mirante <b>${esc(r.version)}</b>. O servidor e o coletor já reiniciaram. Esta página ainda é da versão antiga: feche e abra de novo com <code>mirante setup</code>.</p>`; }
    return;
  }
  if (b.id === 'rollbtn') {
    if (!confirm('Voltar para a versão anterior? O servidor e o coletor daqui reiniciam.')) return;
    const r = await act(b, () => api('POST', 'update/rollback'), '', false);
    if (r && r.ok) { $('main').innerHTML = `<h2>Versão anterior</h2><p class="lead">Este computador voltou para o Mirante <b>${esc(r.version)}</b>. Feche esta página e abra de novo com <code>mirante setup</code>.</p>`; }
    return;
  }
  if (d.net) {
    const body = d.net === 'tailscale' ? { mode: 'tailscale', port: $('tsport').value } :
      { mode: 'lan', ip: $('lanip').value, name: $('lanname').value === 'host' ? $('lanname').selectedOptions[0].textContent.split(' ')[0] : $('lanip').value, tls: $('lantls').checked };
    const r = await act(b, async () => {
      const r = await api('POST', 'network', body);
      if (flow === 'solo') await api('POST', 'solo', {});
      if (flow === 'server') await api('POST', 'service/server');
      return r;
    }, 'Conexão salva');
    if (r) { flow = ''; show('tablets'); }
    return;
  }
  if (b.id === 'pairbtn') {
    const r = await act(b, () => api('POST', 'pair', { internet: !!($('pairnet') && $('pairnet').checked) }), '', false);
    if (r) {
      $('pairout').innerHTML = `${r.profile ? `<h3>1. Instale o certificado deste computador (uma vez)</h3><div class="qr"><img src="${r.profileQr}" alt="QR code do certificado"><div>
          <p><b>iPad:</b> aponte a câmera, baixe o perfil e instale em Ajustes → Geral → VPN e Gerenciamento de Dispositivo. Depois ligue a confiança em Ajustes → Geral → Sobre → <b>Ajustes de Confiança de Certificados</b>.</p>
          <p><b>Android:</b> abra <a href="${esc(r.androidCert)}">${esc(r.androidCert)}</a> e instale em Configurações → Segurança → Criptografia e credenciais → Instalar certificado → <b>Certificado CA</b>.</p></div></div><h3>2. Pareie</h3>` : ''}
        <div class="qr" style="margin-top:14px"><img src="${r.qr}" alt="QR code de pareamento"><div><p>Aponte a câmera do tablet para o QR code, ou abra <a href="${esc(r.url.split('#')[0])}" target="_blank" rel="noopener">${esc(r.url.split('#')[0])}</a> e digite:</p><p class="code">${esc(r.code)}</p>
        <p class="note">Vale 10 minutos, uma vez. No iPad, instale primeiro o Mirante na Tela de Início (Compartilhar → Adicionar à Tela de Início) e pareie por lá: ela guarda o acesso separado do Safari.</p></div></div>`;
    }
    return;
  }
  if (b.id === 'invbtn') {
    const r = await act(b, () => api('POST', 'invite', { name: $('invname').value }));
    if (r) $('invout').innerHTML = `<p>No outro computador, instale o Mirante e escolha <b>Ligar a um servidor</b>. Cole este código (ele contém a senha daquele computador: mande só para você mesmo):</p><div class="inv">${esc(r.code)}</div>
      <button class="btn" data-copy="${esc(r.code)}" style="margin-top:8px">Copiar</button><p class="note">Instalar: <code>curl -fsSL https://raw.githubusercontent.com/ArturParanayba/mirante/main/install.sh | sh</code></p>`;
    return;
  }
  if (d.copy) { navigator.clipboard.writeText(d.copy).then(() => toast('Copiado')); return; }
  if (d.rmagent) { if (confirm('Remover este computador? Ele deixa de mandar dados até receber um convite novo.')) act(b, () => api('DELETE', 'agents/' + encodeURIComponent(d.rmagent)), 'Removido'); return; }
  if (b.id === 'caladd') return act(b, () => api('POST', 'calendars', { name: $('calname').value, color: $('calcolor').value, url: $('calurl').value }), 'Agenda adicionada');
  if (d.rmcal) return act(b, () => api('DELETE', 'calendars/' + encodeURIComponent(d.rmcal)), 'Agenda removida');
  if (b.id === 'tsave') return act(b, () => api('POST', 'trello/key', { key: $('tkey').value, token: $('ttok').value }), 'Chave e token guardados');
  if (b.id === 'tboardsave') return act(b, () => api('POST', 'trello/board', { board: $('tboard').value, columns: [$('tc1').value, $('tc2').value, $('tc3').value], done: $('tdone').value }), 'Quadro salvo');
  if (b.id === 'trm') { if (confirm('Desligar o Trello? A chave e o token saem deste computador.')) act(b, () => api('DELETE', 'trello'), 'Trello desligado'); return; }
  if (b.id === 'wsearch') {
    const out = $('wres'); out.innerHTML = '';
    const r = await act(b, () => api('GET', 'weather/search?q=' + encodeURIComponent($('wq').value)), '', false);
    if (r) { WRES = r; $('wres').innerHTML = r.map((p, i) => `<div class="item"><span class="grow">${esc(p.name)} <small>${esc([p.region, p.country].filter(Boolean).join(', '))}</small></span><button class="btn go" data-wpick="${i}">Usar</button></div>`).join(''); }
    return;
  }
  if (d.wpick) return act(b, () => api('POST', 'weather', WRES[+d.wpick]), 'Clima salvo');
  if (b.id === 'wrm') return act(b, () => api('DELETE', 'weather'), 'Clima removido');
  if (b.id === 'ckadd') return act(b, () => api('POST', 'checks', { name: $('ckname').value, url: $('ckurl').value, expect: $('ckexp').value }), 'Site adicionado');
  if (d.rmcheck) return act(b, () => api('DELETE', 'checks/' + encodeURIComponent(d.rmcheck)), 'Site removido');
  if (d.svc) return act(b, () => api('POST', 'service/' + d.svc), 'Serviço ligado');
  if (b.id === 'joinbtn') return act(b, () => api('POST', 'join', { code: $('invcode').value }), 'Ligado ao servidor');
  if (b.id === 'csave') return act(b, () => api('POST', 'collector', { docker: $('cdocker').checked, github: $('cgh').checked, music: $('cmusic').checked, batteries: $('cbat').checked, ci: $('cci').value.split(/\s+/).filter(Boolean) }), 'Salvo');
  if (b.id === 'ghload') {
    const r = await act(b, () => api('GET', 'gh/repos'), '', false);
    if (r) $('ghlist').innerHTML = r.slice(0, 40).map(n => `<div class="item"><span class="grow">${esc(n)}</span><button class="btn" data-addrepo="${esc(n)}">Adicionar</button></div>`).join('');
    return;
  }
  if (d.addrepo) { const t = $('cci'); if (!t.value.split(/\s+/).includes(d.addrepo)) t.value = (t.value.trim() + '\n' + d.addrepo).trim(); b.closest('.item').remove(); return; }
  if (b.id === 'deckadd') { $('decklist').insertAdjacentHTML('beforeend', btnRow({ id: 'b' + Date.now().toString(36), tab: 'fav', label: '', kind: 'app', icon: 'app-window', color: '#94a3b8' })); return; }
  if (d.rmbtn !== undefined) { b.closest('.item').remove(); return; }
  if (b.id === 'decksave') return act(b, () => api('POST', 'deck', readDeck()), 'Botões salvos');
  if (d.hook) {
    const card = b.closest('.card'), out = card.querySelector('.hookout');
    const r = await act(b, () => api('GET', `hooks/${d.hook}?on=${d.on}`), '', false);
    if (!r) return;
    const changed = r.diff.some(l => l.op === '+' || l.op === '-');
    out.innerHTML = changed ? `<p class="note" style="margin-top:12px">Mudança em <code>${esc(r.file)}</code>:</p><div class="diff">${r.diff.map(l => `<div class="${l.op === '+' ? 'a' : l.op === '-' ? 'd' : l.op === '…' ? 'e' : ''}">${l.op === '…' ? '   …' : esc(l.op + ' ' + l.text)}</div>`).join('')}</div>
      <button class="btn go" data-hookapply="${esc(d.hook)}" data-on="${d.on}" style="margin-top:10px">${d.on === '1' ? 'Gravar' : 'Remover'}</button>` : '<p class="okmsg">Nada a mudar.</p>';
    return;
  }
  if (d.hookapply) return act(b, () => api('POST', `hooks/${d.hookapply}?on=${d.on}`), d.on === '1' ? 'Gancho gravado' : 'Gancho removido');
  if (d.pane) return act(b, () => api('POST', 'pane/' + d.pane));
  if (b.id === 'permcheck') { await act(b, () => api('POST', 'perms/check')); toast('O coletor reiniciou e está verificando…'); setTimeout(load, 5000); return; }
  if (b.id === 'signbtn') return act(b, () => api('POST', 'sign'), 'Assinado');
});
let WRES = [];


/* ---------- tela do tablet (layout) ---------- */
const MAX_PAGES = 30;
let LE = null, LCAT = [], LTPL = [], LPAGE = 0, LDIRTY = false, LDRAG = null;
const LW = [[0.8, 'estreita'], [1, 'normal'], [1.25, 'larga'], [1.5, 'mais larga']];
const lcat = t => LCAT.find(c => c.type === t) || { name: t, sizes: ['m'], default: 'm' };
const lnoadd = t => lcat(t).once && lplaced(t);
let LOPEN = '';
const lplaced = t => LE.pages.some(p => (p.cols || []).some(c => c.items.some(w => w.type === t)));
const SZ = { s: 'pequeno', m: 'médio', l: 'grande' };
function layoutView() {
  LPAGE = Math.min(LPAGE, LE.pages.length - 1);
  const p = LE.pages[LPAGE], kinds = LE.pages.map(q => q.kind);
  const tabs = LE.pages.map((q, i) => `<button class="btn n${i === LPAGE ? ' go' : ''}" data-lpg="${i}">${i + 1}. ${esc(q.name)}</button>`).join('');
  let body = '';
  if (p.kind === 'cols') {
    body = `<div class="row" style="margin:12px 0"><span class="note" style="margin-right:auto">${p.cols.length} coluna${p.cols.length > 1 ? 's' : ''} · arraste os widgets para mudar de lugar</span>
      <button class="btn n" data-lcol="-">− Coluna</button><button class="btn n" data-lcol="+">+ Coluna</button></div>
      <div class="lcols" style="grid-template-columns:${p.cols.map(c => `minmax(0,${c.w}fr)`).join(' ')}">${p.cols.map((c, ci) => `<div class="lcol" data-ci="${ci}">
        <select data-lw="${ci}" aria-label="Largura da coluna">${LW.map(([v, n]) => `<option value="${v}"${v === LW.reduce((a, [x]) => Math.abs(x - c.w) < Math.abs(a - c.w) ? x : a, 1) ? ' selected' : ''}>largura ${n}</option>`).join('')}</select>
        ${c.items.map((w, wi) => { const t = lcat(w.type), cfg = w.cfg || {}, tag = cfg.label || cfg.title || cfg.key, nm = !t.once && tag ? (w.type === 'value' ? 'Valor' : t.name) + ' · ' + tag : t.name;
          const miss = (t.fields || []).some(f => f.required && !cfg[f.key]);
          const form = LOPEN === w.id && t.fields ? `<div class="lwf">${t.fields.map(f => `<label>${esc(f.label)}<input data-lf="${ci}:${wi}:${f.key}" maxlength="200" value="${esc(cfg[f.key] || '')}" placeholder="${esc(f.placeholder || '')}"></label>`).join('')}
            ${w.type === 'value' ? '<p class="note">Mande o valor de qualquer computador ligado ao servidor: <code>mirante push NOME 42</code></p>' : ''}${w.type === 'zones' ? '<p class="note">O fuso é o nome IANA: <code>Europe/Lisbon</code>, <code>America/New_York</code>, <code>Asia/Tokyo</code>.</p>' : ''}${w.type === 'status' ? '<p class="note">Disponíveis: anthropic, openai, github, cloudflare, vercel, supabase, npm.</p>' : ''}${w.type.startsWith('gh-') ? '<p class="note">Vazio mostra todos. Separe com vírgula; <code>dono/*</code> pega todos de um dono. Ligue o GitHub em Coletor.</p>' : ''}</div>` : '';
          return `<div class="lw${miss ? ' miss' : ''}" draggable="true" data-ci="${ci}" data-wi="${wi}"><b title="${esc(nm)}">${esc(nm)}</b>
          ${t.fields ? `<button class="x cfg" data-lcfg="${esc(w.id)}" aria-label="Ajustes do widget" title="Ajustes">⋯</button>` : ''}
          ${t.sizes.length > 1 ? `<select data-lsz="${ci}:${wi}" aria-label="Tamanho">${t.sizes.map(s => `<option value="${s}"${s === w.size ? ' selected' : ''}>${SZ[s]}</option>`).join('')}</select>` : `<small>${SZ[w.size] || ''}</small>`}
          ${t.fixed ? '<small title="É por ele que o tablet responde aos pedidos">fixo</small>' : `<button class="x" data-lrm="${ci}:${wi}" aria-label="Remover">×</button>`}</div>${form}`; }).join('')}
        <select data-ladd="${ci}"><option value="">+ widget</option>${LCAT.filter(t => !lnoadd(t.type)).map(t => `<option value="${t.type}">${esc(t.name)}</option>`).join('')}</select></div>`).join('')}</div>`;
  } else body = `<p class="note" style="margin:14px 0">${p.kind === 'deck' ? 'O deck de atalhos' : 'O quadro de tarefas do Trello'} ocupa a página inteira.</p>`;
  return `<h2>Tela do tablet</h2><p class="lead">Páginas, colunas e widgets. Depois de salvar, o tablet muda sozinho em alguns segundos. No tablet também dá para editar: segure o dedo num card, ou Ajustes → Editar a tela.</p>
    <div class="card"><h3 style="margin-top:0">Modelos prontos</h3><div class="row">${LTPL.map((t, i) => `<button class="btn n" data-ltpl="${i}" title="${esc(t.desc)}">${esc(t.name)}</button>`).join('')}</div>
      <p class="note">O modelo substitui a arrumação abaixo; nada muda no tablet até você salvar.</p></div>
    <div class="row" style="margin:16px 0 6px">${tabs}<span style="flex:1"></span>
      <button class="btn n" data-ladp="cols">+ Página</button>${kinds.includes('deck') ? '' : '<button class="btn n" data-ladp="deck">+ Deck</button>'}${kinds.includes('tarefas') ? '' : '<button class="btn n" data-ladp="tarefas">+ Tarefas</button>'}</div>
    <div class="card"><div class="row"><label>Nome da página<input id="lpname" maxlength="24" value="${esc(p.name)}"></label>
      <button class="btn n" data-lmv="-">← Mover</button><button class="btn n" data-lmv="+">Mover →</button><button class="btn red n" data-lrmp>Remover página</button></div>${body}</div>
    <div class="row" style="margin-top:16px"><button class="btn go n" id="lsave">Salvar no tablet</button><button class="btn n" id="lreset"${LDIRTY ? '' : ' disabled'}>Descartar mudanças</button>${LDIRTY ? '<span class="pill warn">não salvo</span>' : ''}</div><p class="err"></p>`;
}
function lrender() { LDIRTY = true; $('main').innerHTML = layoutView(); }
function lfail(msg) { const e = document.querySelector('main .err'); if (e) e.textContent = msg; else toast(msg); }
document.addEventListener('click', e => {
  const b = e.target.closest('[data-lcfg],[data-lpg],[data-lcol],[data-lrm],[data-ltpl],[data-ladp],[data-lmv],[data-lrmp],#lsave,#lreset'); if (!b || !LE) return;
  e.stopImmediatePropagation();
  const d = b.dataset, p = LE.pages[LPAGE];
  if (d.lcfg) { LOPEN = LOPEN === d.lcfg ? '' : d.lcfg; $('main').innerHTML = layoutView(); return; }
  if (d.lpg) { LPAGE = +d.lpg; $('main').innerHTML = layoutView(); return; }
  if (d.lcol) {
    if (d.lcol === '+') { if (p.cols.length >= 4) return lfail('No máximo 4 colunas'); p.cols.push({ w: 1, items: [] }); }
    else { if (p.cols.length <= 1) return lfail('A página precisa de pelo menos 1 coluna');
      const last = p.cols[p.cols.length - 1], prev = p.cols[p.cols.length - 2];
      if (prev.items.length + last.items.length > 8) return lfail('A coluna ao lado ficaria com mais de 8 widgets'); prev.items.push(...last.items); p.cols.pop(); }
    return lrender();
  }
  if (d.lrm) { const [ci, wi] = d.lrm.split(':').map(Number); p.cols[ci].items.splice(wi, 1); return lrender(); }
  if (d.ltpl) { if (!confirm('Trocar a arrumação pelo modelo ' + LTPL[+d.ltpl].name + '?')) return; LE = JSON.parse(JSON.stringify(LTPL[+d.ltpl].layout)); LPAGE = 0; return lrender(); }
  if (d.ladp) {
    if (LE.pages.length >= MAX_PAGES) return lfail(`No máximo ${MAX_PAGES} páginas`);
    let id = d.ladp === 'cols' ? 'p' + (LE.pages.length + 1) : d.ladp; while (LE.pages.some(q => q.id === id)) id += 'x';
    LE.pages.splice(LPAGE + 1, 0, d.ladp === 'cols' ? { id, name: 'Página ' + (LE.pages.length + 1), kind: 'cols', cols: [{ w: 1, items: [] }, { w: 1, items: [] }] } : { id, name: d.ladp === 'deck' ? 'Deck' : 'Tarefas', kind: d.ladp });
    LPAGE++; return lrender();
  }
  if (d.lmv) { const to = LPAGE + (d.lmv === '+' ? 1 : -1); if (to < 0 || to >= LE.pages.length) return; LE.pages.splice(to, 0, LE.pages.splice(LPAGE, 1)[0]); LPAGE = to; return lrender(); }
  if (d.lrmp !== undefined) {
    if (LE.pages.length <= 1) return lfail('O tablet precisa de pelo menos uma página');
    if ((p.cols || []).some(c => c.items.some(w => lcat(w.type).fixed))) return lfail('Esta página tem as autorizações: mova-as para outra página antes');
    LE.pages.splice(LPAGE, 1); LPAGE = Math.max(0, LPAGE - 1); return lrender();
  }
  if (b.id === 'lreset') { LE = null; return show('layout'); }
  if (b.id === 'lsave') {
    b.disabled = true;
    api('POST', 'layout', LE).then(() => { LDIRTY = false; LE = null; toast('Salvo. O tablet muda sozinho em alguns segundos.'); return show('layout'); })
      .catch(err => { b.disabled = false; lfail(err.message); });
  }
}, true);
document.addEventListener('change', e => {
  const t = e.target; if (!LE || !t.closest('main')) return;
  const p = LE.pages[LPAGE];
  if (t.id === 'lpname') { p.name = t.value.trim().slice(0, 24) || p.name; return lrender(); }
  if (t.dataset.lw) { p.cols[+t.dataset.lw].w = +t.value; return lrender(); }
  if (t.dataset.lsz) { const [ci, wi] = t.dataset.lsz.split(':').map(Number); p.cols[ci].items[wi].size = t.value; return lrender(); }
  if (t.dataset.ladd && t.value) {
    const c = p.cols[+t.dataset.ladd]; if (c.items.length >= 8) return lfail('Essa coluna já tem 8 widgets');
    let id = 'w-' + t.value, n = 2; const has = x => LE.pages.some(q => (q.cols || []).some(cc => cc.items.some(w => w.id === x)));
    while (has(id)) id = 'w-' + t.value + '-' + n++;
    c.items.push({ id, type: t.value, size: lcat(t.value).default }); if ((lcat(t.value).fields || []).some(f => f.required)) LOPEN = id; return lrender();
  }
  if (t.dataset.lf) {
    const [ci, wi, k] = t.dataset.lf.split(':'), w = p.cols[+ci].items[+wi]; let v = t.value.trim();
    if (k === 'key') v = v.toLowerCase();
    w.cfg = Object.assign({}, w.cfg); if (v) w.cfg[k] = v; else delete w.cfg[k];
    if (!Object.keys(w.cfg).length) delete w.cfg;
    return lrender();
  }
});
document.addEventListener('dragstart', e => { const w = e.target.closest && e.target.closest('.lw'); if (!w) return; LDRAG = [+w.dataset.ci, +w.dataset.wi]; e.dataTransfer.effectAllowed = 'move'; w.classList.add('drag'); });
document.addEventListener('dragover', e => { if (LDRAG && e.target.closest('.lcol')) { e.preventDefault(); document.querySelectorAll('.lcol').forEach(c => c.classList.toggle('over', c === e.target.closest('.lcol'))); } });
document.addEventListener('dragend', () => { LDRAG = null; document.querySelectorAll('.lcol.over,.lw.drag').forEach(c => c.classList.remove('over', 'drag')); });
document.addEventListener('drop', e => {
  const col = e.target.closest('.lcol'); if (!LDRAG || !col) return; e.preventDefault();
  const p = LE.pages[LPAGE], [fc, fw] = LDRAG, tc = +col.dataset.ci, to = p.cols[tc];
  if (tc !== fc && to.items.length >= 8) { LDRAG = null; return lfail('Essa coluna já tem 8 widgets'); }
  // the drop position: before the first widget whose middle is below the pointer
  let at = [...col.querySelectorAll('.lw')].findIndex(el => { const r = el.getBoundingClientRect(); return e.clientY < r.top + r.height / 2; });
  if (at < 0) at = to.items.length;
  const [it] = p.cols[fc].items.splice(fw, 1);
  if (tc === fc && fw < at) at--;
  to.items.splice(at, 0, it); LDRAG = null; lrender();
});

if (!KEY) $('main').innerHTML = '<h2>Link incompleto</h2><p class="lead">Abra a página pelo link que o <code>mirante setup</code> mostrou no terminal.</p>';
else load().catch(e => { $('main').innerHTML = `<h2>Não consegui carregar</h2><p class="lead">${esc(e.message)}</p>`; });
