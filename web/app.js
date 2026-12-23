'use strict';
{
// a widget that is not on the screen gets a detached stand-in, so its drawing code simply has nowhere to draw
const STUBS = {};
const $ = id => document.getElementById(id) || STUBS[id] || (STUBS[id] = document.createElement('div'));
const esc = s => String(s).replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const pad = n => String(n).padStart(2, '0');
const hm = d => pad(d.getHours()) + ':' + pad(d.getMinutes());
const br = n => String(n).replace('.', ',');
const MIN = 60000, H = 60 * MIN, D = 24 * H;
const dur = ms => { ms = Math.max(0, ms); const d = Math.floor(ms / D), h = Math.floor(ms % D / H), m = Math.floor(ms % H / MIN);
  return d ? `${d} d ${h} h` : h ? `${h} h ${pad(m)} min` : `${m} min`; };
const ago = ms => ms < MIN ? 'agora' : ms < H ? `${Math.floor(ms / MIN)} min` : `${Math.floor(ms / H)} h ${pad(Math.floor(ms % H / MIN))}`;
const cap = s => s.charAt(0).toUpperCase() + s.slice(1);
// AI tools: name, short name and color. Tools Mirante does not know show with their id and a neutral color.
const TOOLS = {
  claude: { name: 'Claude Code', short: 'Claude', color: '#e07a55' },
  codex: { name: 'Codex', short: 'Codex', color: '#e8eaee' },
  gemini: { name: 'Gemini CLI', short: 'Gemini', color: '#60a5fa' },
  copilot: { name: 'Copilot CLI', short: 'Copilot', color: '#c084fc' },
  grok: { name: 'Grok Build', short: 'Grok', color: '#cbd5e1' },
  cursor: { name: 'Cursor', short: 'Cursor', color: '#2dd4bf' },
  antigravity: { name: 'Antigravity', short: 'Antigravity', color: '#4ade80' }
};
const toolOf = t => TOOLS[t] || { name: String(t || 'IA'), short: String(t || 'IA'), color: '#8b919c' };
const ICON = new Proxy({
  claude: '<svg viewBox="0 0 24 24" width="18" height="18" aria-label="Claude"><g stroke="#e07a55" stroke-width="2.4" stroke-linecap="round"><path d="M12 3v18M3 12h18M5.6 5.6l12.8 12.8M18.4 5.6 5.6 18.4"/></g></svg>',
  codex: '<svg viewBox="0 0 24 24" width="18" height="18" aria-label="Codex"><g fill="none" stroke="#e8eaee" stroke-width="2.2"><circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="4.5"/></g></svg>',
  gemini: '<svg viewBox="0 0 24 24" width="18" height="18" aria-label="Gemini"><path fill="#60a5fa" d="M12 2c.6 5.4 4.6 9.4 10 10-5.4.6-9.4 4.6-10 10-.6-5.4-4.6-9.4-10-10 5.4-.6 9.4-4.6 10-10z"/></svg>'
}, { get: (o, k) => o[k] || `<svg viewBox="0 0 24 24" width="18" height="18" aria-label="${esc(toolOf(k).short)}"><rect x="2.5" y="2.5" width="19" height="19" rx="6" fill="none" stroke="${toolOf(k).color}" stroke-width="2"/><text x="12" y="16.3" text-anchor="middle" font-size="11" font-weight="800" font-family="system-ui" fill="${toolOf(k).color}">${esc(toolOf(k).short[0].toUpperCase())}</text></svg>` });
const t0 = Date.now();
const DEMO = location.protocol === 'file:' || new URLSearchParams(location.search).has('demo');
let seed = 7; const rnd = () => (seed = seed * 16807 % 2147483647) / 2147483647;

/* ---------- sample data (the real agent will fill these) ---------- */
let ACC = [{ id: 'pessoal', c: '#4ade80' }, { id: 'trabalho', c: '#60a5fa' }, { id: 'cliente', c: '#f472b6' }];
const col = a => (ACC.find(x => x.id === a) || { c: '#8b919c' }).c;
const base = new Date(t0); base.setSeconds(0, 0); base.setMinutes(Math.floor(base.getMinutes() / 5) * 5);
const ev = (offMin, len, n, acc, where, people, desc) => ({ id: 'e' + offMin, s: new Date(+base + offMin * MIN), e: new Date(+base + (offMin + len) * MIN), n, acc, where: where.split(' · ')[0], link: where.split(' · ')[1] ? 'https://' + where.split(' · ')[1] : '', people, desc });
const place = e => e.where || (e.link ? (/zoom\.us/.test(e.link) ? 'Zoom' : /teams\./.test(e.link) ? 'Teams' : 'Google Meet') : '');
let EVENTS = [
  ev(-20, 45, 'Daily do time', 'trabalho', 'Google Meet · meet.google.com/aaa-bbbb-ccc', ['você', 'Ana', 'Bruno', 'Carla', 'Diego'], 'Status da API de pagamentos e do redesign do site. Bloqueios.'),
  ev(90, 30, 'Call com o cliente · infraestrutura', 'cliente', 'Google Meet · meet.google.com/ddd-eeee-fff', ['você', 'Marina', 'Paulo'], 'Revisar o plan de staging antes do apply. Levar o diff do infra-terraform.'),
  ev(240, 60, 'Academia', 'pessoal', 'Academia do bairro', [], ''),
  ev(1440 - 120, 60, 'Planejamento da sprint', 'trabalho', 'Google Meet · meet.google.com/ggg-hhhh-iii', ['você', 'Ana', 'Bruno', 'Carla', 'Diego', 'Elisa'], 'Fechar escopo da sprint 49.'),
  ev(1440 + 60, 90, 'Almoço com o time', 'pessoal', 'Restaurante no Centro', ['você', 'Bruno', 'Carla'], ''),
  ev(2880 + 30, 30, 'Dentista', 'pessoal', 'Clínica Sorriso · sala 4', [], 'Limpeza semestral.'),
  ev(4320 + 600, 60, 'Demo para o cliente', 'cliente', 'Google Meet · meet.google.com/jjj-kkkk-lll', ['você', 'Marina', 'Paulo', 'Renata'], 'Demo do dashboard novo.')
];
let APPROVALS = [
  { tool: 'claude', app: 'Claude Code', proj: 'api-pagamentos', pc: 'servidor', kind: 'Bash', cwd: '~/code/api-pagamentos', left: 90,
    cmd: 'npm run test -- --filter fila && npm run lint',
    input: { command: 'npm run test -- --filter fila && npm run lint', description: 'Roda os testes da fila e o lint', timeout: 120000 },
    said: 'Ajustei o consumidor da fila para reprocessar mensagens com backoff exponencial e limite de 5 tentativas. Vou rodar os testes da fila e o lint antes de abrir o PR.',
    always: ['Bash(npm run test:*) · neste projeto, neste computador'] }
];
APPROVALS.forEach((a, i) => { a.id = 'a' + i; a.session = a.proj; });
const LATER = { tool: 'codex', app: 'Codex', proj: 'infra-terraform', pc: 'Mac mini', kind: 'Comando', cwd: '~/code/infra-terraform', left: 120,
  cmd: 'terraform plan -out=plan.tfplan -var-file=envs/staging.tfvars',
  input: { command: ['terraform', 'plan', '-out=plan.tfplan', '-var-file=envs/staging.tfvars'], sandbox: 'workspace-write', network: true },
  said: 'Atualizei o módulo do bucket de logs para a nova política de retenção. Preciso gerar o plan de staging para conferir o diff.', id: 'a9', session: 'infra-terraform' };
let SESSIONS = [
  { tool: 'claude', proj: 'api-pagamentos', pc: 'servidor', st: 'wait', since: 2 * MIN, start: 74 * MIN, model: 'Opus 5.5', tok: '412k', ctx: [96, 200], branch: 'feat/pix-retentativas', cwd: '~/code/api-pagamentos',
    msg: 'Ajustei o consumidor da fila para reprocessar mensagens com backoff exponencial e limite de 5 tentativas. Vou rodar os testes da fila e o lint antes de abrir o PR.',
    tools: [[2, 'Bash', 'npm run test -- --filter fila'], [4, 'Edit', 'src/fila/consumer.ts'], [6, 'Edit', 'src/fila/retry.ts'], [9, 'Read', 'src/fila/consumer.ts'], [11, 'Grep', 'maxAttempts']] },
  { tool: 'claude', proj: 'app-receitas', pc: 'Mac mini', st: 'done', since: 6 * MIN, start: 3 * H, model: 'Opus 5.5', tok: '1,2M', ctx: [148, 200], branch: 'main', cwd: '~/code/app-receitas',
    msg: 'Pronto: a tela de cardápio agora agrupa por refeição e mostra as calorias por item. Os 42 testes passaram. Quer que eu abra o PR?',
    tools: [[6, 'Bash', 'pnpm test'], [9, 'Edit', 'app/cardapio/page.tsx'], [14, 'Write', 'app/cardapio/Grupo.tsx']] },
  { tool: 'claude', proj: 'mirante', pc: 'Mac mini', st: 'work', since: 1 * MIN, start: 40 * MIN, model: 'Opus 5.5', tok: '220k', ctx: [61, 200], branch: 'main', cwd: '~/code/mirante',
    msg: 'Escrevendo as telas de detalhe de cada card.', tools: [[1, 'Write', 'web/index.html'], [3, 'Bash', 'node --check p.js']] },
  { tool: 'codex', proj: 'infra-terraform', pc: 'Mac mini', st: 'work', since: 4 * MIN, start: 2 * H, model: 'gpt-5.4 · high', tok: '187k', ctx: [42, 256], branch: 'chore/retencao-logs', cwd: '~/code/infra-terraform',
    msg: 'Atualizando o módulo do bucket de logs para a nova política de retenção.', tools: [[4, 'shell', 'terraform fmt -recursive'], [7, 'apply_patch', 'modules/logs/main.tf']] },
  { tool: 'claude', proj: 'site-redesign', pc: 'servidor', st: 'work', since: 11 * MIN, start: 5 * H, model: 'Sonnet 5.5', tok: '640k', ctx: [120, 200], branch: 'feat/nova-home', cwd: '~/code/site-redesign',
    msg: 'Rodando o Playwright para comparar os screenshots da home.', tools: [[11, 'Bash', 'npx playwright test home'], [15, 'Edit', 'web/styles/home.css']] },
  { tool: 'codex', proj: 'dashboard-vendas', pc: 'Mac mini', st: 'idle', since: 74 * MIN, start: 6 * H, model: 'gpt-5.4 · medium', tok: '95k', ctx: [30, 256], branch: 'main', cwd: '~/code/dashboard-vendas',
    msg: 'Documentei os novos endpoints em docs/api.md.', tools: [[74, 'apply_patch', 'docs/api.md']] },
  { tool: 'claude', proj: 'otel-bridge', pc: 'servidor', st: 'idle', since: 2 * H + 5 * MIN, start: 9 * H, model: 'Sonnet 5.5', tok: '300k', ctx: [70, 200], branch: 'main', cwd: '~/code/otel-bridge',
    msg: 'O exportador agora reenvia spans quando o coletor volta. Tudo testado.', tools: [[125, 'Bash', 'go test ./...']] }
];
SESSIONS.forEach(s => { s.id = s.proj; s.where = { 'app-receitas': 'vscode', mirante: 'terminal', 'infra-terraform': 'chatgpt', 'dashboard-vendas': 'vscode' }[s.proj] || 'terminal'; });
let MEET = { on: true, app: 'Google Meet', ev: 0, since: t0 - 12 * MIN, mic: true, cam: true, hand: false, leaveAt: 0 };
const ST = { wait: ['precisa de você', 'var(--red)'], done: ['terminou · sua vez', 'var(--blue)'], work: ['trabalhando', 'var(--amber)'], idle: ['parada', 'var(--dim)'] };
let LIMITS = [
  { who: 'claude', k: '5 horas', used: 34, win: 5 * H, reset: 2 * H + 36 * MIN },
  { who: 'claude', k: 'Semanal', used: 52, win: 7 * D, reset: 3 * D + 4 * H },
  { who: 'codex', k: '5 horas', used: 12, win: 5 * H, reset: 4 * H + 6 * MIN },
  { who: 'codex', k: 'Semanal', used: 27, win: 7 * D, reset: 5 * D + 12 * H }
];
LIMITS.forEach(L => { L.plan = L.who === 'claude' ? 'Max 5x' : 'Pro'; L.at = t0 - MIN; });
LIMITS.forEach(L => {                                          // usage history inside the window: steps of work, flats of rest
  const e = (L.win - L.reset) / L.win, n = 48; let w = []; for (let i = 0; i < n; i++) w.push(rnd() < .35 ? 0 : rnd());
  const sum = w.reduce((a, b) => a + b, 0) || 1; let acc = 0;
  L.hist = [[0, 0]].concat(w.map((v, i) => { acc += v / sum * L.used; return [(i + 1) / n * e, acc]; }));
});
let PCS = [
  { nm: 'Mac mini', up: '6 d 3 h', chip: 'M4', cores: '10 núcleos (4P + 6E)', temp: '48 °C', load: '2,41', ram: [11.2, 16], swap: 2.1, press: 'normal',
    mem: [['Apps', 6.8, '#a78bfa'], ['Wired', 2.1, '#f472b6'], ['Comprimida', 2.3, '#fb923c'], ['Cache', 3.1, '#60a5fa'], ['Livre', 1.7, 'rgba(255,255,255,.12)']],
    disks: [['Interno', 71, 256], ['Externo', 48, 480], ['Backup', 22, 1000]],
    procs: [['claude', 18.2, '1,4 GB'], ['node (vite)', 9.5, '820 MB'], ['Google Chrome', 7.1, '2,3 GB'], ['codex', 4.3, '610 MB'], ['Docker VM', 3.8, '3,1 GB'], ['WindowServer', 2.9, '410 MB']] },
  { nm: 'servidor', up: '34 d 20 h', chip: 'load 3,09', cores: '12 threads', temp: '61 °C', load: '3,09', ram: [20.4, 31], swap: 0.8, press: '6,7 GB livres',
    mem: [['Usada', 17.1, '#a78bfa'], ['Compartilhada', 3.3, '#f472b6'], ['Cache', 9.9, '#60a5fa'], ['Livre', 0.9, 'rgba(255,255,255,.12)']],
    disks: [['/', 63, 512]],
    procs: [['VirtualBoxVM (Win 10)', 22.5, '8,0 GB'], ['claude', 14.1, '1,1 GB'], ['node', 8.0, '950 MB'], ['postgres', 0.9, '410 MB'], ['glances', 1.2, '120 MB']] }
];
PCS.forEach((p, k) => {
  let v = 20 + k * 20, d = 400 + k * 300; p.hist = []; p.down = []; p.upl = [];
  for (let i = 0; i < 60; i++) { v = Math.max(3, Math.min(97, v + (rnd() - .5) * 14)); p.hist.push(v); d = Math.max(20, d + (rnd() - .5) * 500); p.down.push(d); p.upl.push(d * (.1 + rnd() * .2)); }
  p.cpu = Math.round(v); p.online = true;
});
const elapsed = L => Math.min(1, Math.max(0, (L.win - L.reset) / L.win));
const last = a => a[a.length - 1];
const topUse = who => { const l = LIMITS.filter(L => L.who === who); return l.length ? Math.max(...l.map(L => L.used)) + '%' : '—'; };
const limitTools = () => [...new Set(LIMITS.map(L => L.who))];
const planOf = who => (LIMITS.find(L => L.who === who && L.plan) || {}).plan || '';
let OFFLINE = false, ERRS = [];
const kb = v => v >= 1024 ? `${br((v / 1024).toFixed(1))} MB/s` : `${Math.round(v)} KB/s`;

/* ---------- charts ---------- */
const figObs = new ResizeObserver(entries => entries.forEach(e => e.target._draw && e.target._draw()));
const charted = new Set();
function chart(box, o) {
  for (const b of charted) if (!b.isConnected) { figObs.unobserve(b); charted.delete(b); }
  charted.add(box);                                       // o: {series:[{pts:[[x 0..1, y]], c, dash, fill}], ymax, xl:[[x,label]], yfmt}
  const draw = () => {
    const W = box.clientWidth, Hh = box.clientHeight; if (!W) return;
    const L = o.yfmt ? 44 : 0, B = o.xl ? 22 : 0, T = 6, R = 6, w = W - L - R, h = Hh - T - B;
    const X = x => (L + x * w).toFixed(1), Y = y => (T + h - y / o.ymax * h).toFixed(1);
    let s = '';
    if (o.yfmt) [0, .5, 1].forEach(f => { s += `<line x1="${L}" x2="${W - R}" y1="${Y(f * o.ymax)}" y2="${Y(f * o.ymax)}" stroke="rgba(255,255,255,.07)"/>
      <text x="${L - 8}" y="${+Y(f * o.ymax) + 4}" text-anchor="end" fill="#8b919c" font-size="12">${esc(o.yfmt(f * o.ymax))}</text>`; });
    (o.xl || []).forEach(([x, t], i, a) => { s += `<text x="${X(x)}" y="${Hh - 4}" fill="#8b919c" font-size="12" text-anchor="${i === 0 ? 'start' : i === a.length - 1 ? 'end' : 'middle'}">${esc(t)}</text>`; });
    o.series.forEach(se => {
      const pts = se.pts.map(([x, y]) => `${X(x)},${Y(Math.min(y, o.ymax))}`).join(' ');
      if (se.fill) s += `<polygon points="${X(se.pts[0][0])},${Y(0)} ${pts} ${X(se.pts[se.pts.length - 1][0])},${Y(0)}" fill="${se.fill}"/>`;
      s += `<polyline points="${pts}" fill="none" stroke="${se.c}" stroke-width="${se.wd || 2.2}" stroke-linejoin="round" ${se.dash ? 'stroke-dasharray="5 5"' : ''}/>`;
    });
    (o.marks || []).forEach(([x, y, c]) => { s += `<circle cx="${X(x)}" cy="${Y(y)}" r="4.5" fill="${c}" stroke="#13161b" stroke-width="2"/>`; });
    box.innerHTML = `<svg viewBox="0 0 ${W} ${Hh}" preserveAspectRatio="none">${s}</svg>`;
  };
  box._draw = draw; figObs.observe(box); draw();
}
const series = (arr, ymax) => arr.map((v, i) => [i / (arr.length - 1), v]);

/* ---------- main cards ---------- */
function clock() {
  const d = new Date();
  $('time').innerHTML = `${hm(d).replace(':', '<span style="opacity:.55">:</span>')}<sup class="num">${pad(d.getSeconds())}</sup>`;
  $('date').textContent = cap(d.toLocaleDateString('pt-BR', { weekday: 'long', day: 'numeric', month: 'long' }));
}
function status() {
  const n = APPROVALS.length;
  $('status').innerHTML = (OFFLINE ? '<span class="w off">sem conexão com o servidor · confira o Wi-Fi e a VPN deste tablet</span>' : '') + PCS.map(p => `<span><i class="dot on${p.online ? '' : ' off'}"></i>${esc(p.nm)}</span>`).join('') +
    limitTools().map(w => `<span>${esc(toolOf(w).short)} <b>${topUse(w)}</b></span>`).join('') + (MEET.on ? `<span style="color:${MEET.mic === false ? 'var(--red)' : 'var(--green)'};font-weight:700">${MEET.mic === false ? 'Mic mudo' : MEET.mic ? 'Mic ligado' : 'Em reunião'}</span>` : '') + (n ? `<span class="w">${n} aguardando</span>` : '') +
    `<button class="gear" data-set aria-label="Ajustes: sons e modo noite"><svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><path d="M4 7h10M18 7h2M4 17h4M12 17h8"/><circle cx="16" cy="7" r="2"/><circle cx="10" cy="17" r="2"/></svg></button>`;
}
const dayKey = d => { const a = new Date(d); a.setHours(0, 0, 0, 0); return +a; };
const dayLabel = k => { const t = dayKey(Date.now()); return k === t ? 'HOJE' : k === t + D ? 'AMANHÃ' : new Date(k).toLocaleDateString('pt-BR', { weekday: 'short', day: 'numeric', month: 'short' }).toUpperCase(); };
function evRows(list, limit) {
  const now = Date.now(); let html = '', last = null;
  list.forEach(e => {
    const k = dayKey(e.s);
    if (k !== last) { last = k; html += `<h4>${esc(dayLabel(k))}</h4>`; }
    const isNow = +e.s <= now, soon = !isNow && e.s - now < 3 * H;
    html += `<button class="ev tap${isNow ? ' now' : ''}" data-ev="${esc(e.id)}"><i class="dot" style="background:${col(e.acc)}"></i><span class="t num">${hm(e.s)}</span>
      <span class="n">${esc(e.n)}</span><span class="in">${isNow ? 'até ' + hm(e.e) : soon ? 'em ' + dur(e.s - now) : ''}</span></button>`;
  });
  return html;
}
function agenda() {
  const now = Date.now();
  const cur = EVENTS.find(e => +e.s <= now && now < +e.e), nxt = EVENTS.find(e => +e.s > now), show = cur || nxt;
  const nx = $('next');
  if (MEET.on) { meetCard(); }
  else {
  nx.className = 'card next tap'; delete nx.dataset.meet;
  const joinBtn = e => e.link ? `<button class="btn allow join" data-meet="join" data-e="${esc(e.id)}">Entrar na reunião</button>` : '';
  if (cur) {
    const p = (now - cur.s) / (cur.e - cur.s) * 100;
    $('next').innerHTML = `<div class="lbl">AGORA · faltam ${dur(cur.e - now)}<span class="more">›</span></div><h3>${esc(cur.n)}</h3>
      <p>${hm(cur.s)}–${hm(cur.e)} · ${esc(place(cur))}${nxt ? ' · depois: ' + esc(nxt.n) : ''}</p><div class="bar"><i style="width:${p.toFixed(1)}%"></i></div>` + joinBtn(cur);
  } else if (nxt) {
    const left = nxt.s - now, ringOn = left <= H;
    $('next').innerHTML = `<div class="lbl">PRÓXIMA · em ${dur(left)}<span class="more">›</span></div>${ringOn ? cdRing(left) : ''}<div${ringOn ? ' class="wring"' : ''}><h3>${esc(nxt.n)}</h3><p>${hm(nxt.s)}–${hm(nxt.e)} · ${esc(place(nxt))}</p></div>` + (left < 10 * MIN ? joinBtn(nxt) : '');
  }
  nx.dataset.ev = show ? show.id : '';
  if (!show) nx.innerHTML = ACC.length ? '<div class="lbl">AGENDA</div><h3>Nada nos próximos dias</h3>' : '<div class="lbl">AGENDA</div><h3>Agenda não configurada</h3><p>No servidor: mirante setup → Agendas</p>';
  }
  $('agenda').innerHTML = evRows(EVENTS.filter(e => +e.e > now && e.s - now < 3 * D));
  $('legend').innerHTML = ACC.map(a => `<span><i class="dot" style="background:${a.c}"></i>${a.id}</span>`).join('');
}
// the ring empties during the last hour before the next event
function cdRing(ms) {
  const f = Math.max(0, Math.min(1, ms / H)), C = 2 * Math.PI * 23, c = ms < 10 * MIN ? 'var(--amber)' : 'var(--blue)';
  return `<div class="cdr" aria-label="faltam ${Math.max(1, Math.floor(ms / MIN))} minutos"><svg viewBox="0 0 56 56" aria-hidden="true"><circle cx="28" cy="28" r="23" fill="none" stroke="rgba(255,255,255,.08)" stroke-width="5"/>
    <circle cx="28" cy="28" r="23" fill="none" stroke="${c}" stroke-width="5" stroke-linecap="round" transform="rotate(-90 28 28)" stroke-dasharray="${(C * f).toFixed(1)} ${C.toFixed(1)}"/></svg>
    <b class="num">${Math.max(1, Math.floor(ms / MIN))}</b><small>min</small></div>`;
}
const countdown = a => `senão volta para o terminal em ${Math.floor(a.left / 60)}:${pad(a.left % 60)}`;
function approval() {
  const a = APPROVALS[0], box = $('approval');
  if (!a) { box.className = 'card'; box.removeAttribute('role'); box.innerHTML = `<div class="idle-ap"><i class="dot on"></i>Nenhuma autorização pendente</div>`; return; }
  box.className = 'card ap tap'; box.setAttribute('role', 'button'); box.tabIndex = 0;
  box.innerHTML = `<div class="who">${ICON[a.tool]}<b>${esc(a.app)}</b><span class="chip">${esc(a.pc)}</span><span>${esc(a.proj)}</span>
      <span style="margin-left:auto">${APPROVALS.length > 1 ? `<span class="chip">1 de ${APPROVALS.length}</span>` : ''}<span class="more" style="margin-left:8px">›</span></span></div>
    <h3>${esc(a.kind)}</h3><div class="cmd">${esc(a.cmd)}</div>
    ${(a.always || []).length ? `<small class="alw">Sempre permitir grava: ${esc(a.always[0])}${a.always.length > 1 ? ` (e mais ${a.always.length - 1} opç${a.always.length > 2 ? 'ões' : 'ão'})` : ''}</small>` : ''}
    <div class="foot"><small class="num cd">${countdown(a)}</small>
      <button class="btn deny" data-dec="0">Negar</button>${(a.always || []).length ? `<button class="btn ghost" data-alw="${a.always.length > 1 ? 'pick' : '1'}">Sempre permitir</button>` : ''}<button class="btn allow" data-dec="1">Permitir</button></div>`;
}
function decide(ok, idx = 0, always = 0) {
  const [a] = APPROVALS.splice(idx, 1); if (!a) return;
  if (!DEMO) send('POST', 'api/approvals/' + encodeURIComponent(a.id), always ? { decision: 'allow', always } : { decision: ok ? 'allow' : 'deny' });
  if (always) { const s = SESSIONS.find(x => x.proj === a.proj); if (s) { s.st = 'work'; s.since = 0; }
    toast(`Sempre permitido · ${(a.always || [])[always - 1] || a.app}`); if (cur && cur.kind === 'approval') { if (APPROVALS.length) cur.arg = 0; else closeSheet(); } render(); return; }
  const s = SESSIONS.find(x => x.proj === a.proj);
  if (s) { s.st = ok ? 'work' : 'done'; s.since = 0; }
  toast(`${ok ? 'Permitido' : 'Negado'} · ${a.app} em ${a.pc}`);
  if (cur && cur.kind === 'approval') { if (APPROVALS.length) cur.arg = 0; else closeSheet(); }
  render();
}
const WHERE = { terminal: 'iTerm', vscode: 'VS Code', claude: 'app Claude', chatgpt: 'ChatGPT' };
const onMac = s => { const m = MACHS.find(x => x.name === s.pc); return DEMO ? s.pc === 'Mac mini' : !!(m && m.os === 'darwin'); };
const focusBtn = (s, cls = 'btn allow') => onMac(s) ? `<button class="${cls}" data-focus="${esc(s.id)}">Abrir no ${esc(WHERE[s.where] || 'Mac')}</button>` : '';
function focus(id) {
  const s = SESSIONS.find(x => x.id === id); if (!s) return;
  if (DEMO) return toast(`Abrindo ${s.proj} no ${WHERE[s.where] || 'Mac'}`);
  send('POST', 'api/sessions/focus', { session: id }, '');
}
// A sessions widget can show only some projects, providers or computers: a list separated by commas, where *
// matches anything and ! takes out (only "!x" entries = everything but x). Empty = everything.
const globRe = p => new RegExp('^' + p.replace(/[.+?^${}()|[\]\\]/g, '\\$&').replace(/\*/g, '.*') + '$', 'i');
function matchList(spec, ...vals) {
  const parts = String(spec || '').split(',').map(x => x.trim()).filter(Boolean); if (!parts.length) return true;
  const inc = parts.filter(p => !p.startsWith('!')), exc = parts.filter(p => p.startsWith('!')).map(p => p.slice(1).trim()).filter(Boolean);
  const hit = p => vals.some(v => v && globRe(p).test(v));
  return (!inc.length || inc.some(hit)) && !exc.some(hit);
}
const sessFilter = cfg => s => matchList(cfg.projects, s.proj) && matchList(cfg.tools, s.tool, toolOf(s.tool).short, toolOf(s.tool).name) && matchList(cfg.pcs, s.pc);
function sessions() {
  document.querySelectorAll('.wg[data-type=sessions]').forEach(wg => sessionsIn(wg, wcfg(wg.dataset.wid)));
}
function sessionsIn(wg, cfg) {
  const q = c => wg.querySelector(c), order = { wait: 0, done: 1, work: 2, idle: 3 };
  const mine = SESSIONS.filter(sessFilter(cfg)), filtered = !!(cfg.projects || cfg.tools || cfg.pcs);
  const list = mine.slice().sort((a, b) => order[a.st] - order[b.st] || a.since - b.since);
  const c = k => mine.filter(s => s.st === k).length;
  q('.sst').textContent = (cfg.title || 'Sessões').toUpperCase();
  q('.ssum').textContent = `${c('wait') + c('done')} esperando você · ${c('work')} trabalhando · ${c('idle')} ${c('idle') === 1 ? 'parada' : 'paradas'}` + (filtered ? ` · filtro: ${[cfg.projects, cfg.tools, cfg.pcs].filter(Boolean).join(' · ')}` : '');
  const next = list.find(s => (s.st === 'wait' || s.st === 'done') && onMac(s));
  q('.jumpw').innerHTML = next ? `<button class="jump" data-focus="${esc(next.id)}" aria-label="Abrir ${esc(next.proj)} no Mac">Ir para ${esc(next.proj)}<svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M7 17 17 7M8 7h9v9"/></svg></button>` : '';
  q('.ssl').innerHTML = (list.length ? '' : `<div class="idle-ap">${filtered && SESSIONS.length ? 'Nenhuma sessão com esse filtro' : 'Nenhuma sessão aberta'}</div>`) + list.map(s => `<button class="ss tap ${s.st}" data-ss="${esc(s.id)}">
      <i class="dot" style="background:${ST[s.st][1]}"></i>${ICON[s.tool]}
      <span class="p">${esc(s.proj)}<small>${esc(s.pc)} · ${s.question ? 'pergunta para você' : ST[s.st][0]}</small></span>
      <span class="a num" style="color:${s.st === 'idle' ? 'var(--mute)' : ST[s.st][1]}">${ago(s.since)}</span></button>`).join('');
}
function ring(L) {
  // Dois arcos que começam no topo e andam no sentido do relógio: o grosso e colorido é o uso;
  // o fino por dentro é quanto da janela já passou. Colorido menor que o fino = sobrando.
  const c = toolOf(L.who).color;
  const arc = (r, f, stroke, w) => {
    f = Math.max(0, Math.min(1, f)); if (f <= 0) return '';
    const C = 2 * Math.PI * r;
    return `<circle cx="60" cy="60" r="${r}" fill="none" stroke="${stroke}" stroke-width="${w}"${f < 1 ? ` transform="rotate(-90 60 60)" stroke-dasharray="${(C * f).toFixed(2)} ${C.toFixed(2)}"` : ''}/>`;
  };
  return `<svg viewBox="0 0 120 120" aria-hidden="true">
    <circle cx="60" cy="60" r="52" fill="none" stroke="rgba(255,255,255,.08)" stroke-width="10"/>${arc(52, L.used / 100, c, 10)}
    <circle cx="60" cy="60" r="41" fill="none" stroke="rgba(255,255,255,.06)" stroke-width="3"/>${arc(41, elapsed(L), 'rgba(255,255,255,.55)', 3)}</svg>`;
}
function pace(L) {
  const gone = elapsed(L) * L.win, rate = L.used / Math.max(gone, MIN), full = (100 - L.used) / rate;
  if (full < L.reset) return [`Nesse ritmo: esgota em ${dur(full)}`, 'var(--red)', rate, full];
  if (L.used < gone / L.win * 100 * .8) return ['Sobra bastante', 'var(--green)', rate, full];
  return ['No ritmo', 'var(--mute)', rate, full];
}
const resetAt = L => { const r = new Date(Date.now() + L.reset); return L.reset > D ? r.toLocaleDateString('pt-BR', { weekday: 'short' }).replace('.', '') + ' ' + hm(r) : hm(r); };
function limits() {
  $('limits').innerHTML = LIMITS.map((L, i) => {
    const [t, c] = pace(L);
    return `<button class="tap" data-lim="${L.who}"><div class="g">${ring(L)}<div class="pv num">${L.used}<span>%</span></div></div>
      <div class="k">${esc(toolOf(L.who).short)} · ${L.k}</div><div class="rs num">${resetAt(L)} · em ${dur(L.reset)}</div>
      <div class="pace" style="color:${c}">${t}</div></button>`;
  }).join('');
  const at = Math.max(0, ...LIMITS.map(L => L.at || 0));
  $('upd').textContent = !LIMITS.length ? 'sem dados ainda' : Date.now() - at < MIN ? 'atualizado agora' : 'atualizado há ' + ago(Date.now() - at);
  $('brand').innerHTML = limitTools().map(w => `<span><b style="color:${toolOf(w).color}">${esc(toolOf(w).short)}</b> ${esc(planOf(w))}</span>`).join('');
}
function pcs() {
  $('pcs').innerHTML = PCS.map((p, i) => `<button class="card pc tap" data-pc="${i}"><div class="nm"><i class="dot on${p.online ? '' : ' off'}"></i>${esc(p.nm)}<span class="more">›</span></div>
      <div class="cpu${p.online ? '' : ' off'}"><b class="num">${p.online ? p.cpu + '%' : 'offline'}</b><span>${p.online ? 'CPU' : p.seen ? 'visto há ' + ago(Date.now() - p.seen) : 'nunca conectou'}</span></div>
      <div class="spark" id="sp${i}"></div>
      <div class="m" style="width:100%"><div class="row"><span>RAM</span><b class="num">${br(p.ram[0])} / ${p.ram[1]} GB</b></div>
        <div class="bar"><i style="width:${(p.ram[0] / p.ram[1] * 100).toFixed(0)}%;background:var(--violet)"></i></div></div>
      <div class="m" style="width:100%"><div class="row"><span>Swap${p.press ? ' · ' + esc(p.press) : ''}</span><b class="num${p.swap > 4 ? ' warn' : ''}">${br(p.swap)} GB</b></div></div>
      ${p.disks.slice().sort((x, y) => y[1] - x[1]).slice(0, 1).map(([n, v]) => `<div class="m" style="width:100%"><div class="row"><span>Disco ${esc(n)}${p.disks.length > 1 ? ` <small>+${p.disks.length - 1}</small>` : ''}</span><b class="num${v > 85 ? ' warn' : ''}">${v}%</b></div>
        <div class="bar"><i style="width:${v}%;background:${v > 85 ? 'var(--amber)' : '#94a3b8'}"></i></div></div>`).join('')}</button>`).join('');   // the card shows the fullest disk; all of them are in the detail sheet
  PCS.forEach((p, i) => chart($('sp' + i), { ymax: 100, series: [{ pts: series(p.hist), c: '#2dd4bf', wd: 2, fill: 'rgba(45,212,191,.12)' }] }));
}

/* ---------- detail sheets ---------- */
let cur = null;                                               // {kind, arg}
function openSheet(kind, arg) { cur = { kind, arg }; $('modal').classList.add('open'); sheet(); $('sheet').scrollTop = 0; }
function closeSheet() { cur = null; $('modal').classList.remove('open'); }
// someone typing in the sheet: redrawing it would replace the field, and the iPad hides the keyboard
const typingIn = el => { const a = document.activeElement; return !!a && el.contains(a) && a.matches('input, textarea, select, [contenteditable]'); };
function sheet() {
  if (!cur || typingIn($('sheet'))) return;
  const el = $('sheet'), top = el.scrollTop, B = { event: evSheet, week: weekSheet, approval: apSheet, session: ssSheet, limit: limSheet, pc: pcSheet, tile: tileSheet, add: addSheet, meet: meetSheet, tcard: tcSheet, info: infoSheet, wx: wxSheet, svc: svSheet, svall: svAllSheet, set: setSheet, lpage: lpageSheet, wadd: waddSheet, tpl: tplSheet, wcfg: wcfgSheet, gh: ghSheet, stx: stxSheet, pglist: pgListSheet, pmset: pmSheet }[cur.kind];
  const out = B(cur.arg); if (!out) { closeSheet(); return; }
  el.innerHTML = `<button class="x" data-close aria-label="Fechar">×</button>` + out.html;
  out.after && out.after(); el.scrollTop = top;
}
function infoSheet() {
  const ex = (used, gone, t, txt, c) => {
    const L = { who: 'claude', used, win: 100, reset: 100 - gone };
    return `<div><div class="g">${ring(L)}<div class="pv num">${used}<span>%</span></div></div><b style="color:${c}">${t}</b><p>${txt}</p></div>`;
  };
  return { html: `<div class="who">Ajuda</div><h3>Como ler os limites</h3>
    <p class="lead">Cada anel tem dois arcos que começam juntos no topo e andam no sentido do relógio.</p>
    <ol class="steps">
      <li><b>Arco grosso colorido</b>: quanto você já usou do limite. O número no meio é esse valor.</li>
      <li><b>Arco fino cinza, por dentro</b>: quanto da janela de tempo já passou até o próximo reset.</li>
      <li><b>Compare os dois.</b> Se o colorido é menor que o cinza, você gasta mais devagar que o tempo passa e vai sobrar. Se é maior, nesse ritmo o limite acaba antes do reset.</li>
    </ol>
    <div class="howto" style="margin-top:14px">
      ${ex(30, 75, 'Sobra bastante', 'Usou 30% com 75% do tempo já passado.', 'var(--green)')}
      ${ex(50, 55, 'No ritmo', 'Uso e tempo andando juntos: termina perto do fim.', 'var(--mute)')}
      ${ex(70, 40, 'Vai esgotar', 'Usou 70% com só 40% do tempo: acaba antes do reset.', 'var(--red)')}
    </div>
    <p class="note">As janelas: <b>5 horas</b> começa na primeira mensagem e zera 5 h depois; <b>semanal</b> zera no dia e hora mostrados embaixo do anel. Toque num anel para ver o gráfico com a projeção do seu ritmo.</p>` };
}
function evSheet(i) {
  const e = EVENTS.find(x => x.id === i), now = Date.now(); if (!e) return null;
  const st = +e.s <= now && now < +e.e ? `Acontecendo agora · faltam ${dur(e.e - now)}` : +e.s > now ? `Começa em ${dur(e.s - now)}` : 'Já terminou';
  const pl = place(e), link = e.link;
  return { html: `<div class="who"><i class="dot" style="background:${col(e.acc)}"></i>Agenda ${esc(e.acc)}</div>
    <h3>${esc(e.n)}</h3><p class="lead">${esc(cap(e.s.toLocaleDateString('pt-BR', { weekday: 'long', day: 'numeric', month: 'long' })))} · ${hm(e.s)}–${hm(e.e)} (${dur(e.e - e.s)})</p>
    <div class="grid2"><div class="box"><dl class="kv"><dt>Situação</dt><dd style="color:var(--blue)">${st}</dd><dt>Local</dt><dd>${esc(pl || '—')}</dd>
      ${link ? `<dt>Link</dt><dd><a href="${esc(link)}" target="_blank" rel="noopener">${esc(link.replace(/^https:\/\//, ''))}</a></dd>` : ''}</dl></div>
    <div class="box"><h5 style="margin-top:0">PARTICIPANTES</h5>${e.people.length ? `<div class="people">${e.people.map(p => `<span>${esc(p)}</span>`).join('')}</div>` : '<span style="color:var(--mute)">Só você</span>'}
      ${e.desc ? `<h5>DESCRIÇÃO</h5><div style="font-size:15px">${esc(e.desc)}</div>` : ''}</div></div>` };
}
function weekSheet() {
  const now = Date.now(), list = EVENTS.filter(e => +e.e > now && e.s - now < 7 * D);
  const per = ACC.map(a => [a, list.filter(e => e.acc === a.id).length]);
  return { html: `<h3>Próximos 7 dias</h3><p class="lead">${list.length} compromissos · ${per.map(([a, n]) => `${n} ${esc(a.id)}`).join(' · ')}</p>
    <div class="ag">${evRows(list)}</div><div class="legend">${ACC.map(a => `<span><i class="dot" style="background:${a.c}"></i>${a.id}</span>`).join('')}</div>` };
}
function apSheet(i) {
  const a = APPROVALS[i]; if (!a) return null;
  const others = APPROVALS.filter((_, k) => k !== i);
  return { html: `<div class="who">${ICON[a.tool]}<b>${esc(a.app)}</b><span class="chip">${esc(a.pc)}</span><span>${esc(a.proj)}</span></div>
    <h3>${esc(a.kind)}</h3><p class="lead num cd">${countdown(a)}</p>
    <div class="cmd">${esc(a.cmd)}</div>
    <div class="foot"><button class="btn ghost" data-ss="${esc(a.session)}">Ver sessão</button><span style="margin-right:auto"></span>
      <button class="btn deny" data-dec="0" data-i="${i}">Negar</button><button class="btn allow" data-dec="1" data-i="${i}">Permitir uma vez</button></div>
    ${(a.always || []).length ? `<h5>SEMPRE PERMITIR</h5><div class="alws">${a.always.map((l, k) => `<button class="btn ghost" data-alw="${k + 1}" data-i="${i}"><b>Sempre permitir</b><small>${esc(l)}</small></button>`).join('')}</div>
      <p class="note">Grava a regra que o ${esc(a.app)} sugeriu, como "Sim, e não perguntar de novo" no terminal. Para desfazer, use /permissions no ${esc(a.app)}.</p>` : ''}
    <h5>O QUE ${esc(toolOf(a.tool).short.toUpperCase())} ESTAVA FAZENDO</h5><div class="msg">${esc(a.said)}</div>
    <div class="grid2" style="margin-top:14px"><div class="box"><dl class="kv"><dt>Ferramenta</dt><dd>${esc(a.kind)}</dd><dt>Pasta</dt><dd>${esc(a.cwd)}</dd><dt>Computador</dt><dd>${esc(a.pc)}</dd></dl></div>
      <div class="box"><h5 style="margin-top:0">PEDIDO COMPLETO</h5><pre class="cmd" style="font-size:13px">${esc(JSON.stringify(a.input, null, 2))}</pre></div></div>
    ${others.length ? `<h5>OUTROS NA FILA</h5>${others.map(o => `<button class="ss tap wait" data-ap="${APPROVALS.indexOf(o)}"><i class="dot" style="background:var(--red)"></i>${ICON[o.tool]}
      <span class="p">${esc(o.proj)}<small>${esc(o.pc)} · ${esc(o.cmd)}</small></span><span class="a">${Math.floor(o.left / 60)}:${pad(o.left % 60)}</span></button>`).join('')}` : ''}` };
}
function ssSheet(p) {
  const s = SESSIONS.find(x => x.id === p); if (!s) return null;
  const ap = APPROVALS.findIndex(a => a.session === p), ctx = s.ctx[1] ? s.ctx[0] / s.ctx[1] * 100 : 0;
  return { html: `<div class="who">${ICON[s.tool]}${esc(toolOf(s.tool).name)}<span class="chip">${esc(s.pc)}</span></div>
    <h3>${esc(s.proj)}</h3><p class="lead" style="color:${ST[s.st][1]}">${cap(ST[s.st][0])} · última atividade ${s.since < MIN ? 'agora' : 'há ' + dur(s.since)}</p>${s.title && s.title !== s.proj ? `<p class="lead" style="margin-top:-6px">${esc(s.title)}</p>` : ''}
    ${s.question ? `<div class="box qbox"><h5 style="margin-top:0">PERGUNTA ESPERANDO VOCÊ</h5><p>${esc(s.question)}</p>${s.options.length ? `<ul class="qopts">${s.options.map(o => `<li>${esc(o)}</li>`).join('')}</ul>` : ''}<small>Responda no computador: traga a janela pelo botão abaixo.</small></div>` : ''}
    <div class="foot" style="margin:0 0 14px">${ap >= 0 ? `<button class="btn allow" data-ap="${ap}">Ver pedido de autorização</button>` : ''}${focusBtn(s, ap >= 0 ? 'btn ghost' : 'btn allow')}${onMac(s) ? '' : `<small>A sessão roda no ${esc(s.pc)}; trazer a janela só funciona no Mac.</small>`}</div>
    <h5 style="margin-top:0">ÚLTIMA MENSAGEM</h5><div class="msg">${esc(s.msg || '—')}</div>
    <div class="grid2" style="margin-top:14px"><div class="box"><dl class="kv"><dt>Modelo</dt><dd>${esc(s.model)}</dd><dt>Começou</dt><dd>${s.start ? 'há ' + dur(s.start) : '—'}</dd>
      ${s.tok ? `<dt>Tokens da sessão</dt><dd>${esc(s.tok)}</dd>` : ''}<dt>Branch</dt><dd>${esc(s.branch)}</dd><dt>Pasta</dt><dd>${esc(s.cwd)}</dd></dl>
      ${s.ctx[0] ? `<div class="m" style="margin-top:10px"><div class="row"><span>Contexto</span><b class="num">${s.ctx[0]}k / ${s.ctx[1]}k</b></div>
      <div class="bar"><i style="width:${ctx.toFixed(0)}%;background:${ctx > 70 ? 'var(--amber)' : 'var(--claude)'}"></i></div></div>` : ''}</div>
    <div class="box"><h5 style="margin-top:0">FERRAMENTAS RECENTES</h5><ul class="tl">${s.tools.length ? '' : '<li><span>—</span></li>'}${s.tools.map(([m, t, d]) => `<li><span>há ${m} min</span><b>${esc(t)}</b><code>${esc(d)}</code></li>`).join('')}</ul></div></div>` };
}
function limSheet(who) {
  const Ls = LIMITS.filter(L => L.who === who), name = toolOf(who).short;
  return { html: `<div class="who">${ICON[who]}Plano ${esc(planOf(who))}</div><h3>Limites do ${name}</h3>
    <p class="lead">A linha tracejada branca é o ritmo que gasta tudo exatamente no reset; a colorida tracejada é a projeção do seu ritmo atual.</p>
    <div class="figs">${Ls.map((L, i) => { const [t, c, rate, full] = pace(L), e = elapsed(L);
      return `<div class="box"><div class="hd" style="margin:0">${esc(L.k.toUpperCase())}<small style="margin-left:auto">reset ${resetAt(L)}</small></div>
      <div class="fig" id="lf${i}"></div>
      <div class="stats" style="margin-top:10px"><div class="stat"><span>Usado</span><b class="num">${L.used}%</b></div>
        <div class="stat"><span>Ritmo</span><b class="num">${br((rate * H).toFixed(L.win > D ? 2 : 1))}%/h</b></div>
        <div class="stat"><span>Tempo de janela</span><b class="num">${Math.round(e * 100)}%</b></div>
        <div class="stat"><span>Projeção</span><b style="color:${c};font-size:15px;white-space:normal">${full < L.reset ? 'esgota em ' + dur(full) : 'sobra ' + Math.round(100 - L.used - rate * L.reset) + '% no reset'}</b></div></div></div>`; }).join('')}</div>`,
    after: () => Ls.forEach((L, i) => {
      const e = Math.max(elapsed(L), .001), fx = L.used / e, cc = toolOf(who).color;
      const end = fx > 100 ? [e * 100 / L.used, 100] : [1, fx];
      chart($('lf' + i), { ymax: 100, yfmt: v => v + '%', xl: [[0, 'início'], ...(e > .14 && e < .86 ? [[e, 'agora']] : []), [1, 'reset']],
        series: [{ pts: [[0, 0], [1, 100]], c: 'rgba(255,255,255,.35)', dash: 1, wd: 1.5 }, { pts: [[e, L.used], end], c: cc, dash: 1, wd: 1.5 },
          { pts: L.hist, c: cc, fill: cc + '26' }], marks: [[e, L.used, cc]] });
    }) };
}
function pcSheet(i) {
  const p = PCS[i]; if (!p) return null; const tot = p.mem.reduce((a, m) => a + m[1], 0) || 1;
  return { html: `<div class="who"><i class="dot on${p.online ? '' : ' off'}"></i>${p.online ? 'Online' : 'Offline'} · ligado há ${esc(p.up)}</div><h3>${esc(p.nm)}</h3><p class="lead">${esc(p.cores)} · temperatura ${esc(p.temp)}</p>
    <div class="stats"><div class="stat"><span>CPU</span><b class="num" style="color:var(--teal)">${p.cpu}%</b></div><div class="stat"><span>Load</span><b class="num">${esc(p.load)}</b></div>
      <div class="stat"><span>RAM</span><b class="num">${br(p.ram[0])} / ${p.ram[1]} GB</b></div><div class="stat"><span>Swap</span><b class="num">${br(p.swap)} GB</b></div>
      <div class="stat"><span>Rede ↓</span><b class="num" style="color:var(--orange)">${kb(last(p.down))}</b></div><div class="stat"><span>Rede ↑</span><b class="num" style="color:var(--blue)">${kb(last(p.upl))}</b></div></div>
    <div class="figs" style="margin-top:14px"><div class="box"><div class="hd" style="margin:0;color:var(--teal)">CPU <small style="margin-left:auto">últimos 2 min</small></div><div class="fig" id="pcf"></div></div>
      <div class="box"><div class="hd" style="margin:0;color:var(--orange)">REDE <small style="margin-left:auto">↓ laranja · ↑ azul</small></div><div class="fig" id="pnf"></div></div></div>
    <div class="grid2" style="margin-top:14px"><div class="box"><div class="hd" style="margin:0 0 10px;color:var(--violet)">MEMÓRIA <small style="margin-left:auto">${esc(p.press)}</small></div>
      <div class="bar stackbar">${p.mem.map(m => `<i style="width:${(m[1] / tot * 100).toFixed(1)}%;background:${m[2]}"></i>`).join('')}</div>
      <div class="lg">${p.mem.map(m => `<span><i class="dot" style="background:${m[2]}"></i>${esc(m[0])} <b class="num">${br(m[1])} GB</b></span>`).join('')}</div>
      <h5>DISCOS</h5>${p.disks.map(([n, v, g]) => `<div class="m" style="margin-bottom:8px"><div class="row"><span>${esc(n)}</span><b class="num${v > 85 ? ' warn' : ''}">${Math.round(g * (100 - v) / 100)} GB livres de ${g} GB</b></div>
        <div class="bar"><i style="width:${v}%;background:${v > 85 ? 'var(--amber)' : '#94a3b8'}"></i></div></div>`).join('')}</div>
    <div class="box"><div class="hd" style="margin:0">PROCESSOS <small style="margin-left:auto">por CPU</small></div>
      <table class="t"><thead><tr><th>Processo</th><th class="r">CPU</th><th class="r">Memória</th></tr></thead><tbody>
      ${p.procs.slice().sort((a, b) => b[1] - a[1]).map(([n, c, m]) => `<tr><td>${esc(n)}</td><td class="r num">${br(c.toFixed(1))}%</td><td class="r num">${esc(m)}</td></tr>`).join('')}</tbody></table></div></div>`,
    after: () => {
      chart($('pcf'), { ymax: 100, yfmt: v => v + '%', xl: [[0, '−2 min'], [1, 'agora']], series: [{ pts: series(p.hist), c: '#2dd4bf', fill: 'rgba(45,212,191,.14)' }] });
      const mx = Math.max(1, ...p.down, ...p.upl) * 1.15;
      chart($('pnf'), { ymax: mx, yfmt: v => v >= 1024 ? br((v / 1024).toFixed(1)) + ' MB' : Math.round(v) + ' KB', xl: [[0, '−2 min'], [1, 'agora']],
        series: [{ pts: series(p.down), c: '#fb923c', fill: 'rgba(251,146,60,.12)' }, { pts: series(p.upl), c: '#60a5fa' }] });
    } };
}

/* ---------- meeting ---------- */
const meetEv = () => EVENTS[MEET.ev] || EVENTS.find(x => x.link && MEET.url && x.link.indexOf(MEET.url) === 0) || EVENTS.find(x => x.link && +x.s <= Date.now() && Date.now() < +x.e) || null;
const meetTitle = () => { const e = meetEv(); return e ? e.n : MEET.title || 'Reunião'; };
const leaving = () => Date.now() - MEET.leaveAt < 3000;
const micBtn = big => MEET.mic === null || MEET.mic === undefined ? `<button class="mbtn mic" data-meet="mic"><i data-lucide="mic"></i>Microfone</button>`
  : `<button class="mbtn mic ${MEET.mic ? 'onn' : 'off'}" data-meet="mic" aria-pressed="${!MEET.mic}"><i data-lucide="${MEET.mic ? 'mic' : 'mic-off'}"></i>${MEET.mic ? 'Mic ligado' : 'Mudo'}</button>`;
const camBtn = big => `<button class="mbtn ${MEET.cam === false ? 'offc' : ''}" data-meet="cam" aria-label="Câmera"><i data-lucide="${MEET.cam === false ? 'video-off' : 'video'}"></i>${big ? (MEET.cam === false ? 'Câmera off' : 'Câmera') : ''}</button>`;
const handBtn = big => `<button class="mbtn hand${MEET.hand ? ' on' : ''}" data-meet="hand" aria-label="Levantar a mão"><i data-lucide="hand"></i>${big ? 'Mão' : ''}</button>`;
const leaveBtn = big => `<button class="mbtn leave" data-meet="leave" aria-label="Sair da reunião">${leaving() ? 'Sair?' : '<i data-lucide="phone-off"></i>' + (big ? 'Sair' : '')}</button>`;
function meetCard() {
  const nx = $('next');
  nx.className = 'card next tap meet'; nx.dataset.meet = 'sheet'; delete nx.dataset.ev;
  nx.innerHTML = `<div class="lbl">EM REUNIÃO · ${esc(MEET.app)} · ${dur(Date.now() - MEET.since)}<span class="more">›</span></div><h3>${esc(meetTitle())}</h3>
    <div class="mrow">${micBtn()}${camBtn()}${handBtn()}${leaveBtn()}</div>`;
  icons();
}
function deckMeet() {
  const el = $('dmeet'), hint = $('dhint');
  if (!MEET.on) { el.innerHTML = ''; hint.hidden = false; return; }
  hint.hidden = true;
  el.innerHTML = `<span class="mt"><i class="dot on"></i>${esc(meetTitle())}</span>${micBtn()}${camBtn()}${leaveBtn()}`;
  icons();
}
function meetAct(a, evId) {
  if (a === 'sheet') return openSheet('meet');
  if (!DEMO) {
    if (a === 'leave' && !leaving()) { MEET.leaveAt = Date.now(); setTimeout(() => { agenda(); deckMeet(); if (cur && cur.kind === 'meet') sheet(); }, 3100); agenda(); deckMeet(); if (cur && cur.kind === 'meet') sheet(); return; }
    if (a === 'join') { const e = EVENTS.find(x => x.id === evId); send('POST', 'api/meeting/join', { event: evId }, `Abrindo ${e ? e.n : 'a reunião'} no computador`); return; }
    send('POST', 'api/meeting/' + a, {}, '');
    return;
  }
  if (a === 'join') {
    const now = Date.now(), e = EVENTS.find(x => +x.s <= now && now < +x.e) || EVENTS.find(x => +x.s > now);
    MEET = { on: true, app: /zoom\.us/.test(e.where) ? 'Zoom' : 'Google Meet', ev: EVENTS.indexOf(e), since: now, mic: false, cam: false, hand: false, leaveAt: 0 };
    toast(`Entrando no ${MEET.app} pelo Mac mini · mic e câmera desligados`);
  } else if (a === 'mic') { MEET.mic = !MEET.mic; toast(MEET.mic ? 'Microfone ligado' : 'Microfone no mudo'); }
  else if (a === 'cam') { MEET.cam = !MEET.cam; toast(MEET.cam ? 'Câmera ligada' : 'Câmera desligada'); }
  else if (a === 'hand') { MEET.hand = !MEET.hand; toast(MEET.hand ? 'Mão levantada' : 'Mão abaixada'); }
  else if (a === 'sysmute') { STATE.sysmic = !STATE.sysmic; toast(STATE.sysmic ? 'Entrada de som do Mac zerada (todas as apps)' : 'Entrada de som do Mac restaurada'); }
  else if (a === 'leave') {
    if (!leaving()) { MEET.leaveAt = Date.now(); setTimeout(() => { agenda(); deckMeet(); if (cur && cur.kind === 'meet') sheet(); }, 3100); }
    else { MEET.on = false; toast('Você saiu da reunião'); if (cur && cur.kind === 'meet') closeSheet(); }
  }
  agenda(); status(); deckMeet(); if (cur && cur.kind === 'meet') sheet();
}
function meetSheet() {
  if (!MEET.on) return null;
  const e = meetEv(), now = Date.now(), link = (e && e.link || MEET.url || '').replace(/^https:\/\//, ''), people = e ? e.people : [];
  return { html: `<div class="who"><i class="dot on"></i>${esc(MEET.app)} · no ${esc(MEET.pc || 'Mac mini')}</div><h3>${esc(meetTitle())}</h3>
    <p class="lead">Na reunião há ${dur(now - MEET.since)}${e ? ` · ${hm(e.s)}–${hm(e.e)} · termina em ${dur(e.e - now)}` : ''}</p>
    <div class="mrow" style="margin:0">${micBtn(1)}${camBtn(1)}${handBtn(1)}${leaveBtn(1)}</div>
    <div class="grid2" style="margin-top:14px"><div class="box"><dl class="kv">${e ? `<dt>Agenda</dt><dd>${esc(e.acc)}</dd>` : ''}${link ? `<dt>Link</dt><dd>${esc(link)}</dd>` : ''}<dt>Participantes</dt><dd>${people.length || '—'}</dd></dl></div>
      <div class="box"><h5 style="margin-top:0">PARTICIPANTES</h5>${people.length ? `<div class="people">${people.map(p => `<span>${esc(p)}</span>`).join('')}</div>` : '<span style="color:var(--mute)">Fora da agenda</span>'}</div></div>
    <div class="foot"><small>O mudo e a câmera são acionados dentro do ${esc(MEET.app)}, então todos na chamada veem o ícone de mudo. Se o app não responder, zere a entrada de som do Mac.</small>
      <button class="btn ghost" data-meet="sysmute">${(DEMO ? STATE.sysmic : MEET.sysIn) ? 'Restaurar entrada' : 'Zerar entrada do Mac'}</button></div>`, after: icons };
}

/* ---------- trello: quadro de exemplo (o servidor troca pelos cartões reais) ---------- */
const TL = [
  ['Em andamento', 'Checkout com PIX', 3, [['Backend', 'blue'], ['Cliente', 'pink']], '**Pronto quando:** o pagamento aprovado aparece no pedido em até 5 segundos.\n**Depende de:** credenciais do banco em produção.'],
  ['Em andamento', 'Tela de recibos no app', 6, [['Frontend', 'purple']], 'Lista de recibos com filtro por mês e botão de compartilhar.'],
  ['Aguardando alguém', 'Credenciais do banco em produção', 2, [['Cliente', 'pink']], '**Pedido:** enviado ao financeiro do cliente na segunda.\n**Sem isso:** o checkout com PIX não vai para produção.'],
  ['Aguardando alguém', 'Revisão de segurança do login', -1, [['Backend', 'blue'], ['Urgente', 'orange']], 'Aguardando o parecer do time de segurança sobre o fluxo de recuperação de senha.'],
  ['Pendências', 'Erro 500 ao exportar CSV grande', 1, [['Bug', 'red'], ['Backend', 'blue']], 'Acontece com mais de 50 mil linhas. Suspeita: timeout do proxy.'],
  ['Pendências', 'Fonte do e-mail quebrada no Outlook', null, [['Bug', 'red'], ['Frontend', 'purple']], ''],
  ['Este mês', 'Migrar o banco para Postgres 17', 12, [['Infra', 'lime']], '**Plano:** réplica lógica, janela de 10 minutos no domingo.'],
  ['Este mês', 'Dashboard de vendas por região', 18, [['Frontend', 'purple'], ['Cliente', 'pink']], ''],
  ['Este mês', 'Alertas de custo na nuvem', 20, [['Infra', 'lime']], 'Avisar no Slack quando o gasto diário passar de 120% da média.'],
  ['Próximos meses', 'App funcionando offline', 45, [['Frontend', 'purple']], ''],
  ['Próximos meses', 'Relatório anual para o cliente', 70, [['Cliente', 'pink']], ''],
  ['Backlog', 'Modo escuro no site', null, [['Frontend', 'purple']], ''],
  ['Backlog', 'Trocar a fila por streams', null, [['Backend', 'blue'], ['Infra', 'lime']], ''],
  ['Backlog', 'Testes de carga no checkout', 30, [['Backend', 'blue']], ''],
  ['Backlog', 'Documentar a API pública', 40, [['Backend', 'blue']], ''],
  ['Feito', 'Login com Google', -5, [['Backend', 'blue'], ['Frontend', 'purple']], ''],
  ['Feito', 'Deploy automático no staging', -9, [['Infra', 'lime']], '']
];
let TCARDS = TL.map((c, i) => ({ id: 't' + i, list: c[0], n: c[1], due: c[2] === null ? null : new Date(dayKey(t0) + c[2] * D + 18 * H), labels: c[3] || [], desc: c[4] || '', url: 'https://trello.com' }));
const LCOL = { green: '#4bce97', yellow: '#f5cd47', orange: '#fea362', red: '#f87168', purple: '#9f8fef', blue: '#579dff', sky: '#6cc3e0', lime: '#94c748', pink: '#e774bb', black: '#8590a2' };
const lcol = c => LCOL[String(c || '').replace(/_(dark|light)$/, '')] || '#8590a2';
let LBL = {}; TCARDS.forEach(c => c.labels.forEach(([n, k]) => { LBL[n] = k; }));
let FILTERS = ['Backend', 'Frontend', 'Infra', 'Bug', 'Cliente', 'Urgente'];
let MOVE_TO = ['Em andamento', 'Aguardando alguém', 'Pendências', 'Feito'];
const EMPTY = { 'Em andamento': 'Nada em andamento.', 'Este mês': 'Nada planejado para este mês.', 'Backlog': 'Backlog vazio.',
  'Aguardando alguém': 'Ninguém sendo esperado.', 'Pendências': 'Sem pendências.', 'Feito': 'Nada concluído ainda.', 'Próximos meses': 'Nada agendado.' };
let tview = 'board', tfilter = '', tcol4 = 'Este mês';
let TCOLS = ['Em andamento', 'Aguardando alguém', 'Pendências'], TEXTRA = ['Este mês', 'Próximos meses', 'Backlog', 'Feito'], TDONE = 'Feito', TBOARD = true;
const ddays = d => Math.round((dayKey(d) - dayKey(Date.now())) / D);
const dueTxt = d => { const n = ddays(d); return n < 0 ? `atrasado ${-n} d` : n === 0 ? 'hoje' : n === 1 ? 'amanhã'
  : d.toLocaleDateString('pt-BR', { day: 'numeric', month: 'short' }).replace('.', '') + (n <= 60 ? ` · em ${n} d` : ''); };
const dueCls = d => { const n = ddays(d); return n < 0 ? 'late' : n <= 3 ? 'soon' : ''; };
const tcard = (c, ln) => `<button class="tc" data-tc="${c.id}">${c.labels.length ? `<span class="lbls">${c.labels.map(([n, k]) => `<span class="lb" style="background:${lcol(k)}">${esc(n)}</span>`).join('')}</span>` : ''}
  <b>${esc(c.n)}</b>${ln ? `<span class="ln">${esc(c.list)}</span>` : ''}${c.due ? `<span class="due ${dueCls(c.due)}"><i data-lucide="clock"></i>${esc(dueTxt(c.due))}</span>` : ''}</button>`;
function renderTrello() {
  if (!TBOARD) { $('tsum').textContent = ''; $('tviews').innerHTML = ''; $('tfilters').innerHTML = '';
    $('tcols').innerHTML = '<div class="colm"><div class="empty">O Trello não está configurado. No servidor: mirante setup → Trello.</div></div>'; return; }
  const open = TCARDS.filter(c => c.list !== TDONE), v = TCARDS.filter(c => !tfilter || c.labels.some(l => l[0] === tfilter));
  const byDue = (a, b) => (a.due ? +a.due : 9e15) - (b.due ? +b.due : 9e15);
  const week = open.filter(c => c.due && ddays(c.due) <= 7).length;
  $('tsum').textContent = `${open.length} cartões abertos · ${week ? week + ' vencendo em 7 dias' : 'nada vencendo nos próximos 7 dias'}`;
  $('tviews').innerHTML = [['board', 'Quadro'], ['due', 'Por prazo']].map(([k, n]) => `<button role="tab" data-tv="${k}" class="${k === tview ? 'act' : ''}" aria-selected="${k === tview}">${n}</button>`).join('');
  $('tfilters').innerHTML = [['', 'Todas']].concat(FILTERS.map(f => [f, f])).map(([k, n]) => `<button data-tf="${esc(k)}" class="${k === tfilter ? 'act' : ''}">${k ? `<i class="dot" style="background:${lcol(LBL[k])}"></i>` : ''}${esc(n)}</button>`).join('');
  let cols;
  if (tview === 'board') cols = TCOLS.concat([tcol4]).map((L, i) => [L, v.filter(c => c.list === L).sort(byDue), i === 3, false]);
  else {
    const vo = v.filter(c => c.list !== TDONE).sort(byDue), d = c => c.due ? ddays(c.due) : 1e9;
    cols = [['Atrasadas', vo.filter(c => d(c) < 0)], ['Próximos 30 dias', vo.filter(c => d(c) >= 0 && d(c) < 30)], ['De 30 a 60 dias', vo.filter(c => d(c) >= 30 && d(c) < 60)], ['Depois ou sem prazo', vo.filter(c => d(c) >= 60)]].map(([L, l]) => [L, l, false, true]);
  }
  $('tcols').innerHTML = cols.map(([L, list, sel, ln]) => `<div class="colm"><h4>${sel ? `<select id="tcol4" aria-label="Lista da quarta coluna">${TEXTRA.map(o => `<option${o === tcol4 ? ' selected' : ''}>${o}</option>`).join('')}</select>` : esc(L)}<small>${list.length}</small></h4>
    <div class="list">${list.length ? list.map(c => tcard(c, ln)).join('') : `<div class="empty">${esc(tview === 'board' ? EMPTY[L] || 'Nada aqui.' : L === 'Atrasadas' ? 'Nada atrasado.' : 'Nada aqui.')}</div>`}</div></div>`).join('');
  icons();
}
const md = s => esc(s).replace(/\*\*(.+?)\*\*/g, '<b>$1</b>').replace(/`(.+?)`/g, '<code>$1</code>').replace(/\n/g, '<br>');
function tcSheet(id) {
  const c = TCARDS.find(x => x.id === id); if (!c) return null;
  const full = c.due ? c.due.toLocaleDateString('pt-BR', { weekday: 'short', day: 'numeric', month: 'long', year: 'numeric' }) + ' às ' + hm(c.due) : '';
  return { html: `${c.labels.length ? `<div class="lbls">${c.labels.map(([n, k]) => `<span class="lb" style="background:${lcol(k)}">${esc(n)}</span>`).join('')}</div>` : ''}
    <h3>${esc(c.n)}</h3><p class="lead">Lista ${esc(c.list)}${c.due ? ` · prazo ${esc(full)} <span class="due ${dueCls(c.due)}" style="margin:0 0 0 6px">${esc(dueTxt(c.due))}</span>` : ''}</p>
    <div class="box desc">${c.desc ? md(c.desc) : '<span style="color:var(--mute)">Sem descrição</span>'}</div>
    <h5>MOVER PARA</h5><div class="foot" style="margin:0;flex-wrap:wrap">${MOVE_TO.filter(l => l !== c.list).map(l => `<button class="btn ghost" data-mv="${esc(l)}" data-id="${c.id}">${esc(l)}</button>`).join('')}</div>
    <div class="foot"><a href="${esc(c.url)}" target="_blank" rel="noopener">Abrir no Trello aqui no tablet</a><span style="margin-right:auto"></span><button class="btn allow" data-otr="${c.id}">Abrir no Mac</button></div>` };
}
document.addEventListener('change', e => { if (e.target.id === 'tcol4') { tcol4 = e.target.value; renderTrello(); } });

/* ---------- deck ---------- */
const PCN = { mac: 'Mac mini', linux: 'servidor' };
const pcName = b => PCN[b.pc] || b.pc;
let MACHS = [{ id: 'mac', name: 'Mac mini' }, { id: 'linux', name: 'servidor' }];
const KIND = { app: 'Abrir app', url: 'Abrir site', keys: 'Atalho de teclado', media: 'Mídia', cmd: 'Comando' };
const TABS = [['fav', 'Favoritos'], ['apps', 'Apps'], ['proj', 'Projetos'], ['media', 'Mídia'], ['sys', 'Sistema']];
const T = (tab, l, i, k, t, c, pc = 'mac', tog) => ({ tab, l, i, k, t, c, pc, tog });
let BUILTIN = [
  T('fav', 'iTerm', 'terminal', 'app', 'iTerm', '#94a3b8'), T('fav', 'VS Code', 'code', 'app', 'Visual Studio Code', '#60a5fa'),
  T('fav', 'Chrome', 'chrome', 'app', 'Google Chrome', '#facc15'), T('fav', 'Claude', 'asterisk', 'app', 'Claude', '#e07a55'),
  T('fav', 'Slack', 'slack', 'app', 'Slack', '#c084fc'), T('fav', 'WhatsApp', 'message-circle', 'app', 'WhatsApp', '#4ade80'),
  T('fav', 'app-receitas', 'folder-code', 'cmd', 'Abre ~/code/app-receitas no VS Code', '#a78bfa'),
  T('fav', 'SSH servidor', 'server', 'cmd', 'Abre o iTerm com ssh servidor', '#2dd4bf'),
  T('fav', 'Tocar', 'play', 'media', 'play/pause', '#4ade80', 'mac', 'play'), T('fav', 'Mudo', 'volume-x', 'media', 'mute', '#f5b83d', 'mac', 'mute'),
  T('fav', 'Print de área', 'scissors', 'keys', '⌘ ⇧ 4', '#f472b6'), T('fav', 'Bloquear', 'lock', 'keys', '⌃ ⌘ Q', '#f87171'),
  T('apps', 'iTerm', 'terminal', 'app', 'iTerm', '#94a3b8'), T('apps', 'VS Code', 'code', 'app', 'Visual Studio Code', '#60a5fa'),
  T('apps', 'Chrome', 'chrome', 'app', 'Google Chrome', '#facc15'), T('apps', 'Firefox', 'globe', 'app', 'Firefox', '#fb923c'),
  T('apps', 'Claude', 'asterisk', 'app', 'Claude', '#e07a55'), T('apps', 'ChatGPT', 'bot', 'app', 'ChatGPT', '#4ade80'),
  T('apps', 'Slack', 'slack', 'app', 'Slack', '#c084fc'), T('apps', 'WhatsApp', 'message-circle', 'app', 'WhatsApp', '#4ade80'),
  T('apps', 'Notion', 'notebook', 'app', 'Notion', '#e8eaee'), T('apps', 'ClickUp', 'list-checks', 'app', 'ClickUp', '#f472b6'),
  T('apps', 'Spotify', 'music', 'app', 'Spotify', '#4ade80'), T('apps', 'Zoom', 'video', 'app', 'zoom.us', '#60a5fa'),
  T('proj', 'app-receitas', 'folder-code', 'cmd', 'Abre ~/code/app-receitas no VS Code', '#a78bfa'),
  T('proj', 'mirante', 'folder-code', 'cmd', 'Abre ~/code/mirante no VS Code', '#a78bfa'),
  T('proj', 'infra-terraform', 'folder-code', 'cmd', 'Abre ~/code/infra-terraform no VS Code', '#f472b6'),
  T('proj', 'dashboard-vendas', 'folder-code', 'cmd', 'Abre ~/code/dashboard-vendas no VS Code', '#f472b6'),
  T('proj', 'SSH servidor', 'server', 'cmd', 'Abre o iTerm com ssh servidor', '#2dd4bf'),
  T('proj', 'VM Win 10', 'monitor', 'cmd', 'VBoxManage startvm "Win 10" --type headless', '#60a5fa', 'linux'),
  T('media', 'Anterior', 'skip-back', 'media', 'faixa anterior', '#4ade80'), T('media', 'Tocar', 'play', 'media', 'play/pause', '#4ade80', 'mac', 'play'),
  T('media', 'Próxima', 'skip-forward', 'media', 'próxima faixa', '#4ade80'), T('media', 'Volume −', 'volume-1', 'media', 'volume −10%', '#2dd4bf'),
  T('media', 'Volume +', 'volume-2', 'media', 'volume +10%', '#2dd4bf'), T('media', 'Mudo', 'volume-x', 'media', 'mute', '#f5b83d', 'mac', 'mute'),
  T('media', 'Spotify', 'music', 'app', 'Spotify', '#4ade80'),
  T('sys', 'Bloquear', 'lock', 'keys', '⌃ ⌘ Q', '#f87171'), T('sys', 'Apagar tela', 'monitor-off', 'cmd', 'pmset displaysleepnow', '#94a3b8'),
  T('sys', 'Print de área', 'scissors', 'cmd', 'flameshot gui', '#f472b6'), T('sys', 'Não perturbe', 'moon', 'cmd', 'shortcuts run "Foco"', '#a78bfa', 'mac', 'dnd'),
  T('sys', 'Docker', 'container', 'app', 'Docker', '#60a5fa'), T('sys', 'Monitor de Atividade', 'activity', 'app', 'Activity Monitor', '#2dd4bf'),
  T('sys', 'Reiniciar monitor', 'rotate-cw', 'cmd', 'systemctl --user restart glances', '#f5b83d', 'linux')
].map((x, n) => Object.assign(x, { id: 'b' + n, away: x.pc === 'linux' }));
let APPS = ['iTerm', 'Terminal', 'Visual Studio Code', 'Google Chrome', 'Firefox', 'Safari', 'Claude', 'ChatGPT', 'Slack', 'WhatsApp', 'Notion', 'Spotify', 'zoom.us', 'Docker', 'Figma'];
const ICONS = ['app-window', 'terminal', 'code', 'globe', 'folder', 'music', 'video', 'message-circle', 'bot', 'server', 'keyboard', 'zap', 'star', 'coffee'];
const STATE = { play: false, mute: false, dnd: false };
const KEY = 'painel.deck.custom.v1';
let CUSTOM = []; if (DEMO) try { CUSTOM = JSON.parse(localStorage.getItem(KEY) || '[]'); } catch (e) { CUSTOM = []; }
const saveCustom = () => { try { localStorage.setItem(KEY, JSON.stringify(CUSTOM)); } catch (e) {} };
let tab = 'fav';
const allTiles = () => BUILTIN.concat(CUSTOM);
// Favoritos: the buttons of the tab plus the ones starred in other tabs (only their ids are kept: same button)
const FAV_KEY = 'painel.deck.favs.v1';
let FAVS = []; if (DEMO) try { FAVS = JSON.parse(localStorage.getItem(FAV_KEY) || '[]'); } catch (e) { FAVS = []; }
const isFav = b => b.tab === 'fav' || FAVS.includes(b.id);
function tabTiles(k) {
  const all = allTiles(), own = all.filter(b => b.tab === k);
  return k !== 'fav' ? own : own.concat(FAVS.map(id => all.find(b => b.id === id)).filter(b => b && b.tab !== 'fav'));
}
function toggleFav(id) {
  const b = allTiles().find(x => x.id === id); if (!b || b.tab === 'fav') return;
  const on = !FAVS.includes(id);
  FAVS = on ? FAVS.concat(id) : FAVS.filter(x => x !== id);
  if (DEMO) try { localStorage.setItem(FAV_KEY, JSON.stringify(FAVS)); } catch (e) {}
  else send('POST', 'api/favs', { id, on }, '');
  deckKey = ''; renderDeck(); sheet(); toast(on ? `"${b.l}" está nos Favoritos` : `"${b.l}" saiu dos Favoritos`);
}
const icons = () => { try { window.lucide && window.lucide.createIcons({ attrs: { 'stroke-width': 1.8 } }); } catch (e) {} };
const tileIcon = b => b.tog === 'play' ? (STATE.play ? 'pause' : 'play') : b.i;
const tileLabel = b => b.tog === 'play' ? (STATE.play ? 'Pausar' : 'Tocar') : b.l;
function renderDeck() {
  $('tabs').innerHTML = TABS.map(([k, n]) => `<button role="tab" data-tab="${k}" class="${k === tab ? 'act' : ''}" aria-selected="${k === tab}">${n}</button>`).join('');
  $('dgrid').innerHTML = tabTiles(tab).map(b => `<button class="tile${b.away ? ' lin' : ''}${tab !== 'fav' && FAVS.includes(b.id) ? ' fv' : ''}${b.tog && STATE[b.tog] ? ' on' : ''}" data-tile="${esc(b.id)}" style="--t:${esc(b.c)}">
      ${b.away ? `<small>${esc(pcName(b))}</small>` : ''}<i data-lucide="${esc(tileIcon(b))}"></i><b>${esc(tileLabel(b))}</b></button>`).join('') +
    `<button class="tile add" data-add><i data-lucide="plus"></i><b>Novo botão</b></button>`;
  icons();
}
function fire(id) {
  const b = allTiles().find(x => x.id === id); if (!b) return;
  if (b.tog) STATE[b.tog] = !STATE[b.tog];
  if (!DEMO) send('POST', `api/deck/${encodeURIComponent(b.mid)}/${encodeURIComponent(b.bid)}`, {}, '');
  const msg = b.tog === 'play' ? (STATE.play ? 'Tocando' : 'Pausado') : b.tog === 'mute' ? (STATE.mute ? 'Som desligado' : 'Som ligado') : b.tog === 'dnd' ? (STATE.dnd ? 'Não perturbe ligado' : 'Não perturbe desligado')
    : { app: 'Abrindo ' + b.l, url: 'Abrindo ' + b.l, keys: 'Atalho ' + b.t + ' enviado', media: b.l, cmd: 'Executando ' + b.l }[b.k];
  toast(`${msg} · ${pcName(b)}`);
  if (b.tog) renderDeck();
  const el = document.querySelector(`.tile[data-tile="${CSS.escape(id)}"]`);
  if (el) { el.classList.add('fired'); setTimeout(() => el.classList.remove('fired'), 450); }
}
function tileSheet(id) {
  const b = allTiles().find(x => x.id === id); if (!b) return null;
  const mine = CUSTOM.some(x => x.id === id);
  return { html: `<div class="who" style="color:${esc(b.c)}"><i data-lucide="${esc(b.i)}"></i>${KIND[b.k]}</div><h3>${esc(b.l)}</h3><p class="lead">Executa no ${esc(pcName(b))}</p>
    <div class="box"><dl class="kv"><dt>Tipo</dt><dd>${KIND[b.k]}</dd><dt>${b.k === 'app' ? 'App' : b.k === 'url' ? 'Endereço' : b.k === 'keys' ? 'Teclas' : 'Ação'}</dt><dd>${esc(b.t)}</dd>
      <dt>Computador</dt><dd>${esc(pcName(b))}</dd><dt>Aba</dt><dd>${esc((TABS.find(t => t[0] === b.tab) || ['', ''])[1])}</dd></dl></div>
    ${b.k === 'cmd' ? '<p class="note" style="margin-top:14px">O comando fica guardado no computador. O tablet só envia o identificador do botão, então ninguém consegue mandar um comando novo pelo painel.</p>' : ''}
    <div class="foot">${mine ? `<button class="btn deny" data-del="${esc(id)}">Remover botão</button>` : '<small>Botão padrão: muda no arquivo de configuração do computador</small>'}
      ${b.tab === 'fav' ? '' : `<button class="btn ghost" data-favt="${esc(id)}"><i data-lucide="star"></i>${FAVS.includes(id) ? 'Tirar dos Favoritos' : 'Favoritar'}</button>`}
      <span style="margin-right:auto"></span><button class="btn allow" data-fire="${esc(id)}">Executar agora</button></div>`, after: icons };
}
function addSheet() {
  const opt = (arr, sel) => arr.map(v => `<option${v === sel ? ' selected' : ''}>${esc(v)}</option>`).join('');
  return { html: `<h3>Novo botão</h3><p class="lead">Vai para a aba ${esc(TABS.find(t => t[0] === tab)[1])}.</p>
    <form class="nb" id="nb" autocomplete="off"><div class="grid2">
      <label for="nb-name">Nome<input id="nb-name" maxlength="24" placeholder="Ex.: Figma" required></label>
      <label for="nb-icon">Ícone<select id="nb-icon">${opt(ICONS, 'app-window')}</select></label>
      <label for="nb-kind">O que faz<select id="nb-kind"><option value="app">Abrir app</option><option value="url">Abrir site</option><option value="keys">Atalho de teclado</option></select></label>
      <label for="nb-pc">Computador<select id="nb-pc">${MACHS.map(m => `<option value="${esc(m.id)}">${esc(m.name)}</option>`).join('')}</select></label>
      <label for="nb-app" id="w-app">App<select id="nb-app">${opt(APPS)}</select></label>
      <label for="nb-url" id="w-url" hidden>Endereço<input id="nb-url" type="url" inputmode="url" placeholder="https://"></label>
      <label for="nb-keys" id="w-keys" hidden>Teclas<input id="nb-keys" placeholder="Ex.: ⌘ ⇧ 5 ou cmd+shift+5"></label>
    </div><p class="note">Comandos e scripts não podem ser criados pelo tablet: eles ficam no arquivo de configuração do computador, para que o painel nunca vire uma porta para rodar qualquer coisa.</p>
    <div class="foot" style="margin:0"><span style="margin-right:auto"></span><button type="button" class="btn ghost" data-close>Cancelar</button><button class="btn allow" type="submit">Adicionar</button></div></form>`,
    after: () => { const k = $('nb-kind'); const sync = () => ['app', 'url', 'keys'].forEach(x => { $('w-' + x).hidden = k.value !== x; }); k.onchange = sync; sync(); $('nb-name').focus(); } };
}
document.addEventListener('submit', e => {
  if (e.target.id !== 'nb') return; e.preventDefault();
  const k = $('nb-kind').value, name = $('nb-name').value.trim();
  const t = k === 'app' ? $('nb-app').value : k === 'url' ? $('nb-url').value.trim() : $('nb-keys').value.trim();
  if (!name || !t) { toast('Preencha o nome e o ' + (k === 'app' ? 'app' : k === 'url' ? 'endereço' : 'atalho')); return; }
  if (!DEMO) { api('POST', 'api/custom', { machine: $('nb-pc').value, tab, label: name, icon: $('nb-icon').value, kind: k, value: t })
    .then(() => { closeSheet(); toast(`Botão "${name}" adicionado`); }).catch(err => toast(err.message)); return; }
  const pc = $('nb-pc').value;
  CUSTOM.push({ id: 'c' + Date.now(), tab, l: name, i: $('nb-icon').value, k, t, c: '#e8eaee', pc, away: pc === 'linux' });
  saveCustom(); closeSheet(); renderDeck(); toast(`Botão "${name}" adicionado`);
});
let lp = null, lpX = 0, lpY = 0, lpDone = false;
document.addEventListener('pointerdown', e => { const t = e.target.closest('.tile[data-tile]'); if (!t) return; lpDone = false; lpX = e.clientX; lpY = e.clientY;
  lp = setTimeout(() => { lpDone = true; openSheet('tile', t.dataset.tile); }, 550); });
document.addEventListener('pointermove', e => { if (lp && Math.hypot(e.clientX - lpX, e.clientY - lpY) > 10) { clearTimeout(lp); lp = null; } });
['pointerup', 'pointercancel'].forEach(n => document.addEventListener(n, () => { clearTimeout(lp); lp = null; }));
document.addEventListener('contextmenu', e => { if (e.target.closest('.tile')) e.preventDefault(); });

/* ---------- weather (Open-Meteo through the server) ---------- */
let WX = null;
const wxIcon = (c, day = true) => c === 0 ? (day ? 'sun' : 'moon') : c <= 2 ? (day ? 'cloud-sun' : 'cloud-moon') : c === 3 ? 'cloud' : c <= 48 ? 'cloud-fog'
  : c <= 57 ? 'cloud-drizzle' : c <= 67 || (c >= 80 && c <= 82) ? 'cloud-rain' : c <= 86 ? 'cloud-snow' : 'cloud-lightning';
const wxText = c => ({ 0: 'Céu limpo', 1: 'Quase limpo', 2: 'Parcialmente nublado', 3: 'Nublado', 45: 'Neblina', 48: 'Neblina', 51: 'Garoa fraca', 53: 'Garoa', 55: 'Garoa forte',
  56: 'Garoa gelada', 57: 'Garoa gelada', 61: 'Chuva fraca', 63: 'Chuva', 65: 'Chuva forte', 66: 'Chuva gelada', 67: 'Chuva gelada', 71: 'Neve fraca', 73: 'Neve', 75: 'Neve forte',
  77: 'Neve', 80: 'Pancadas fracas', 81: 'Pancadas de chuva', 82: 'Pancadas fortes', 85: 'Neve', 86: 'Neve', 95: 'Trovoadas', 96: 'Trovoadas com granizo', 99: 'Trovoadas com granizo' })[c] || '';
const deg = v => Math.round(v) + '°';
function weather() {
  const el = $('wx');
  if (!WX) { el.hidden = true; return; }
  el.hidden = false;
  el.innerHTML = `<i data-lucide="${wxIcon(WX.code, WX.day)}"></i><b class="num">${deg(WX.temp)}</b>
    <span class="num">↑${deg(WX.max)} ↓${deg(WX.min)}</span>${WX.rain >= 20 ? `<span class="num rain"><i data-lucide="umbrella"></i>${WX.rain}%</span>` : `<span class="d">${esc(wxText(WX.code))}</span>`}`;
  icons();
}
function wxSheet() {
  if (!WX) return null;
  const t = WX.tomorrow;
  return { html: `<div class="who"><i data-lucide="map-pin"></i>${esc(WX.place)} · atualizado ${Date.now() - WX.at < MIN ? 'agora' : 'há ' + ago(Date.now() - WX.at)}</div>
    <h3>${deg(WX.temp)} · ${esc(wxText(WX.code))}</h3><p class="lead">Sensação de ${deg(WX.feels)} · hoje ↑${deg(WX.max)} ↓${deg(WX.min)} · chance de chuva ${WX.rain}%</p>
    <div class="hours">${(WX.hours || []).map((h, i) => { const d = new Date(h.at), day = d.getHours() >= 6 && d.getHours() < 18;
      return `<div${i === 0 ? ' class="now"' : ''}><small>${i === 0 ? 'agora' : pad(d.getHours()) + 'h'}</small><i data-lucide="${wxIcon(h.code, day)}"></i><b class="num">${deg(h.temp)}</b><span class="num${h.rain >= 40 ? ' rain' : ''}">${h.rain}%</span></div>`; }).join('')}</div>
    ${t ? `<div class="box" style="margin-top:14px;display:flex;align-items:center;gap:12px"><i data-lucide="${wxIcon(t.code)}" style="width:34px;height:34px"></i>
      <div><b>Amanhã · ${esc(wxText(t.code))}</b><div style="color:var(--mute)">↑${deg(t.max)} ↓${deg(t.min)} · chance de chuva ${t.rain}%</div></div></div>` : ''}
    <p class="note" style="margin-top:14px">Previsão do Open-Meteo, lida pelo servidor a cada 15 minutos.</p>`, after: icons };
}

/* ---------- GitHub and pushed values ---------- */
let GH = null, VALS = {};
const wcfg = id => { for (const p of (EDIT || LAYOUT).pages) for (const c of p.cols || []) for (const w of c.items) if (w.id === id) return w.cfg || {}; return {}; };
const repoMatch = (repos, r) => { const ps = String(repos || '').toLowerCase().split(/[\s,]+/).filter(Boolean); r = r.toLowerCase();
  return !ps.length || ps.some(p => p.endsWith('/*') ? r.startsWith(p.slice(0, -1)) : p.includes('/') ? r === p : r.split('/')[1] === p); };
const GHI = {
  pr: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="6" cy="6" r="2.6"/><circle cx="6" cy="18" r="2.6"/><circle cx="18" cy="18" r="2.6"/><path d="M6 8.6v6.8M18 15.4V9a3 3 0 0 0-3-3h-4M13 3.5 10.5 6 13 8.5"/></svg>',
  issue: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="1.6" fill="currentColor"/></svg>',
  bell: '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9M10.3 21a1.94 1.94 0 0 0 3.4 0"/></svg>'
};
const agoD = ms => ms < D ? ago(ms) : Math.floor(ms / D) + ' d';
const CI_T = { success: ['var(--green)', 'CI ok'], failure: ['var(--red)', 'CI falhou'], pending: ['var(--amber)', 'CI rodando'] };
const REV_T = { approved: 'aprovado', changes: 'pediram mudanças', required: 'esperando revisão' };
const WHY = { review_requested: 'pediram sua revisão', mention: 'mencionaram você', team_mention: 'mencionaram seu time', assign: 'atribuído a você', author: 'você abriu', comment: 'você comentou',
  ci_activity: 'CI', state_change: 'mudou de estado', subscribed: 'você acompanha', manual: 'você acompanha', security_alert: 'alerta de segurança', approval_requested: 'pedem sua aprovação' };
function ghRow(k, it) {
  const num = it.number ? ' #' + it.number : '';
  let ic = GHI.pr, col = 'var(--mute)', sub = it.repo + num, right = agoD(Date.now() - it.updated);
  if (k === 'reviews') { col = '#c084fc'; sub += it.author ? ' · ' + it.author : ''; }
  if (k === 'mine') { const c = CI_T[it.ci]; col = c ? c[0] : 'var(--mute)'; right = c ? c[1] : right; sub += it.draft ? ' · rascunho' : it.review ? ' · ' + REV_T[it.review] : ''; }
  if (k === 'issues') { ic = GHI.issue; col = 'var(--green)'; sub += it.labels && it.labels.length ? ' · ' + it.labels.join(', ') : ''; }
  if (k === 'notifs') { ic = it.kind === 'PullRequest' ? GHI.pr : it.kind === 'Issue' ? GHI.issue : GHI.bell; col = 'var(--blue)'; sub = it.repo + (WHY[it.reason] ? ' · ' + WHY[it.reason] : ''); }
  return `<button class="gr tap" data-gh="${esc(k)}|${esc(it.url)}"><span class="gi" style="color:${col}">${ic}</span><span class="p">${esc(it.title)}<small>${esc(sub)}</small></span><span class="a"${k === 'mine' && it.ci ? ` style="color:${col}"` : ''}>${esc(right)}</span></button>`;
}
function github() {
  document.querySelectorAll('.wg [data-ghw]').forEach(box => {
    const k = box.dataset.ghw, cfg = wcfg(box.closest('.wg').dataset.wid), n = box.querySelector('.ghn'), l = box.querySelector('.ghl');
    if (!GH) { n.textContent = ''; l.innerHTML = `<div class="empty">Ligue o GitHub no coletor de um computador que tenha o <b>gh</b>: mirante setup → Coletor.</div>`; return; }
    if (GH.err && !GH.login) { n.textContent = ''; l.innerHTML = `<div class="empty">${esc(GH.err)}</div>`; return; }
    const all = GH[k] || [], list = all.filter(it => repoMatch(cfg.repos, it.repo)), total = cfg.repos ? list.length : GH[k + 'N'];
    n.textContent = total ? String(total) + (total > all.length && !cfg.repos ? '' : '') : '';
    l.innerHTML = list.length ? list.map(it => ghRow(k, it)).join('') : `<div class="empty">${{ reviews: 'Nenhum PR esperando você', mine: 'Nenhum PR seu aberto', issues: 'Nenhuma issue com você', notifs: 'Nada novo' }[k]}</div>`;
  });
}
function ghSheet(arg) {
  const i = arg.indexOf('|'), k = arg.slice(0, i), url = arg.slice(i + 1), it = GH && (GH[k] || []).find(x => x.url === url); if (!it) return null;
  const c = CI_T[it.ci];
  return { html: `<div class="who">${GH_ICON} ${esc(it.repo)}${it.number ? ' · #' + it.number : ''}</div><h3>${esc(it.title)}</h3>
    <div class="box"><dl class="kv">${it.author ? `<dt>Autor</dt><dd>${esc(it.author)}</dd>` : ''}${c ? `<dt>CI</dt><dd style="color:${c[0]}">${c[1]}</dd>` : ''}${it.review ? `<dt>Revisão</dt><dd>${cap(REV_T[it.review])}</dd>` : ''}
      ${it.draft ? '<dt>Rascunho</dt><dd>Sim</dd>' : ''}${it.labels && it.labels.length ? `<dt>Etiquetas</dt><dd>${esc(it.labels.join(', '))}</dd>` : ''}${it.reason ? `<dt>Motivo</dt><dd>${esc(cap(WHY[it.reason] || it.reason))}</dd>` : ''}
      <dt>Atualizado</dt><dd>há ${dur(Math.max(MIN, Date.now() - it.updated))}</dd></dl></div>
    <div class="lrow"><button class="btn allow" data-ghopen="${esc(it.url)}">Abrir no computador</button></div>
    <p class="note">${GH.login ? 'Conta ' + esc(GH.login) + ' · ' : ''}lido há ${ago(Date.now() - GH.at)} pelo gh do computador; o Mirante só lê, não muda nada no GitHub.</p>` };
}
const vfmt = v => v.num === undefined || v.num === null ? v.text : Math.abs(v.num) >= 1e6 ? br((v.num / 1e6).toFixed(1)) + ' mi' : v.num.toLocaleString('pt-BR', { maximumFractionDigits: 2 });
function values() {
  document.querySelectorAll('.wg[data-type=value]').forEach(wg => {
    const cfg = wcfg(wg.dataset.wid), v = VALS[cfg.key], q = c => wg.querySelector(c);
    q('.vl').textContent = (cfg.label || cfg.key || 'valor').toUpperCase();
    q('.vu').textContent = v && v.num !== undefined && v.num !== null ? cfg.unit || '' : '';
    q('.vv').textContent = v ? vfmt(v) : '—'; q('.vv').classList.toggle('txt', !!v && (v.num === undefined || v.num === null));
    const pc = v && (MACHS.find(m => m.id === v.from) || {}).name;
    q('.va').textContent = !cfg.key ? 'Toque e segure para ajustar o nome do valor' : v ? 'há ' + ago(Date.now() - v.at) + (pc ? ' · ' + pc : '') : `esperando: mirante push ${cfg.key} 42`;
    const h = v && v.hist || [], sp = q('.vsp'); sp.hidden = h.length < 2;
    if (h.length > 1) { const lo = Math.min(...h), hi = Math.max(...h), r = hi - lo || 1; chart(sp, { ymax: 1, series: [{ pts: series(h.map(x => (x - lo) / r * .9 + .05)), c: '#2dd4bf', wd: 2, fill: 'rgba(45,212,191,.1)' }] }); }
  });
}

/* ---------- status pages, pomodoro, notes, music, world clocks ---------- */
let EXT = [], NOTES = {}, MUSIC = null, BATS = [];
const ST_T = { ok: ['var(--green)', 'no ar'], minor: ['var(--amber)', 'instável'], major: ['var(--red)', 'com problema'], maint: ['var(--blue)', 'manutenção'], off: ['var(--dim)', 'sem leitura'] };
const IMPACT = { none: 'sem impacto', minor: 'pequeno', major: 'grande', critical: 'crítico', maintenance: 'manutenção' };
const INC_ST = { investigating: 'investigando', identified: 'causa encontrada', monitoring: 'monitorando', resolved: 'resolvido', postmortem: 'análise publicada' };
const firstOf = t => { for (const p of (EDIT || LAYOUT).pages) for (const c of p.cols || []) for (const w of c.items) if (w.type === t) return w; return null; };
function extStatus() {
  document.querySelectorAll('.wg[data-type=status]').forEach(wg => {
    const ids = String(wcfg(wg.dataset.wid).providers || '').toLowerCase().split(/[\s,;]+/).filter(Boolean);
    const list = ids.length ? ids.map(id => EXT.find(x => x.id === id)).filter(Boolean) : EXT.filter(x => ['anthropic', 'openai', 'github'].includes(x.id));
    const bad = list.filter(x => x.state === 'minor' || x.state === 'major').length;
    wg.querySelector('.stsum').textContent = !list.length ? '' : bad ? `${bad} com problema` : 'tudo no ar';
    wg.querySelector('.stl').innerHTML = list.length ? list.map(x => `<button class="sx tap" data-stx="${esc(x.id)}"><i class="dot" style="background:${ST_T[x.state][0]}"></i><b>${esc(x.name)}</b><span style="color:${x.state === 'ok' ? 'var(--mute)' : ST_T[x.state][0]}">${x.incidents.length ? esc(x.incidents[0].name) : ST_T[x.state][1]}</span></button>`).join('')
      : `<div class="empty">${DEMO ? '' : 'Lendo as páginas de status…'}</div>`;
  });
}
function stxSheet(id) {
  const x = EXT.find(e => e.id === id); if (!x) return null;
  return { html: `<div class="who"><i class="dot" style="background:${ST_T[x.state][0]}"></i>Página de status · ${esc(x.url.replace(/^https?:\/\//, ''))}</div><h3>${esc(x.name)}</h3>
    <p class="lead" style="color:${ST_T[x.state][0]}">${cap(ST_T[x.state][1])} · ${esc(x.desc)}</p>
    ${x.incidents.map(i => `<div class="box"><b>${esc(i.name)}</b><dl class="kv"><dt>Situação</dt><dd>${esc(cap(INC_ST[i.status] || i.status))}</dd><dt>Impacto</dt><dd>${esc(cap(IMPACT[i.impact] || i.impact))}</dd><dt>Atualizado</dt><dd>há ${dur(Math.max(MIN, Date.now() - i.updated))}</dd></dl></div>`).join('')}
    ${x.comps.length ? `<h5>PARTES AFETADAS</h5><p>${x.comps.map(esc).join(' · ')}</p>` : ''}
    <p class="note">Lido pelo servidor a cada 3 minutos${Date.now() - x.at < MIN ? '; última leitura agora' : ', há ' + ago(Date.now() - x.at)}.</p>` };
}

const POMO_SLOT = 'mirante.pomo.v1';
let POMO = (() => { try { return JSON.parse(localStorage.getItem(POMO_SLOT)) || null; } catch (e) { return null; } })() || { mode: 'idle', end: 0, left: 0, n: 0, day: '' };
const pomoMin = k => { const w = firstOf('pomodoro'), v = +((w && w.cfg) || {})[k]; return v >= 1 && v <= 180 ? v : k === 'focus' ? 25 : 5; };
const pomoSave = () => { try { localStorage.setItem(POMO_SLOT, JSON.stringify(POMO)); } catch (e) {} };
const mmss = ms => { const t = Math.max(0, Math.ceil(ms / 1000)); return pad(Math.floor(t / 60)) + ':' + pad(t % 60); };
function pomoAct(a) {
  const now = Date.now(), today = new Date().toDateString();
  if (POMO.day !== today) { POMO.day = today; POMO.n = 0; }
  if (a === 'start') Object.assign(POMO, { mode: 'focus', end: now + pomoMin('focus') * MIN, left: 0 });
  if (a === 'pause') { POMO.left = POMO.end - now; POMO.end = 0; }
  if (a === 'resume') { POMO.end = now + POMO.left; POMO.left = 0; }
  if (a === 'reset') Object.assign(POMO, { mode: 'idle', end: 0, left: 0 });
  if (a === 'skip') { POMO.end = now; pomoTick(); return; }
  if (a === 'more') { if (POMO.end) POMO.end += 5 * MIN; else POMO.left += 5 * MIN; toast('Mais 5 minutos'); }
  pomoSave(); pomo();
}
function pomoTick() {
  if (POMO.mode === 'idle' || !POMO.end || Date.now() < POMO.end) return pomo();
  if (POMO.mode === 'focus') { POMO.n++; Object.assign(POMO, { mode: 'pause', end: Date.now() + pomoMin('pause') * MIN }); if (PREF.sndMeet) play('meet'); flash('rgba(45,212,191,.8)'); wakeUp(); toast(`Fim do foco. Pausa de ${pomoMin('pause')} min`); }
  else { Object.assign(POMO, { mode: 'idle', end: 0 }); if (PREF.sndDone) play('done'); flash('rgba(96,165,250,.8)'); toast('Fim da pausa'); }
  pomoSave(); pomo();
}
function pomo() {
  document.querySelectorAll('.wg[data-type=pomodoro] .pomo').forEach(b => {
    const run = POMO.mode !== 'idle', paused = run && !POMO.end, total = (POMO.mode === 'pause' ? pomoMin('pause') : pomoMin('focus')) * MIN;
    const left = !run ? total : paused ? POMO.left : POMO.end - Date.now();
    b.querySelector('.pmt').textContent = mmss(left);
    b.querySelector('.pmh').firstChild.textContent = POMO.mode === 'pause' ? 'PAUSA' : run ? 'FOCO' : 'POMODORO';
    b.classList.toggle('pz', POMO.mode === 'pause'); b.classList.toggle('pmon', run && !paused);
    b.querySelector('.pmr').textContent = POMO.n && POMO.day === new Date().toDateString() ? `${POMO.n} hoje` : '';
    b.querySelector('.pmbar i').style.width = (run ? Math.min(100, Math.max(0, (1 - left / total) * 100)) : 0) + '%';
    const btn = (a, t, cls = 'ghost') => `<button class="btn ${cls}" data-pm="${a}">${t}</button>`;
    const html = !run ? btn('start', `Começar ${pomoMin('focus')} min`, 'allow') : paused ? btn('resume', 'Continuar', 'allow') + btn('reset', 'Zerar') : btn('pause', 'Pausar') + btn('more', '+5 min') + btn('skip', POMO.mode === 'focus' ? 'Pular' : 'Pular pausa');
    const pb = b.querySelector('.pmb'); if (pb.dataset.k !== html) { pb.dataset.k = html; pb.innerHTML = html; }
  });
}

// adjusting the pomodoro right on the widget: the minutes go to its settings in the layout, like the ⋯ of the editor
const PM_FOCUS = [15, 20, 25, 30, 45, 50, 60, 90], PM_PAUSE = [5, 10, 15, 20, 30];
function pmSheet() {
  const chips = (k, list) => list.map(v => `<button class="chip pmc${pomoMin(k) === v ? ' act' : ''}" data-pmv="${k}:${v}">${v}</button>`).join('');
  const run = POMO.mode !== 'idle';
  return { html: `<div class="who" style="color:#f472b6">Pomodoro</div><h3>Ajustar o pomodoro</h3>
    <h5>MINUTOS DE FOCO</h5><div class="pmcs">${chips('focus', PM_FOCUS)}</div>
    <h5>MINUTOS DE PAUSA</h5><div class="pmcs">${chips('pause', PM_PAUSE)}</div>
    <p class="note">${run ? 'Vale a partir do próximo ciclo; para o atual, use +5 min ou Pular. ' : ''}Fica salvo na tela do tablet, para todos os tablets.</p>` };
}
function pomoSet(k, v) {
  const L = clone(LAYOUT); let w = null;
  for (const p of L.pages) for (const c of p.cols || []) for (const x of c.items) if (x.type === 'pomodoro' && !w) w = x;
  if (!w) return;
  w.cfg = Object.assign({}, w.cfg, { [k]: String(v) });
  const done = () => { pomo(); sheet(); };
  if (DEMO) { LAYOUT = L; layoutKey = JSON.stringify(L); return done(); }
  api('PUT', 'api/layout', L).then(saved => { layoutKey = ''; useLayout(saved); done(); }).catch(e => toast(e.message));
}

// calendar by days: one cell per day, side by side when there is room
const isAllDay = e => { const s = e.s, len = e.e - e.s; return s.getHours() === 0 && s.getMinutes() === 0 && len >= 23 * H && Math.abs(len / D - Math.round(len / D)) < .05; };
function days() {
  document.querySelectorAll('.wg[data-type=days]').forEach(wg => {
    const cfg = wcfg(wg.dataset.wid), size = wg.classList.contains('w-s') ? 's' : wg.classList.contains('w-l') ? 'l' : 'm';
    const n = Math.min(14, Math.max(1, Math.round(+cfg.days) || { s: 3, m: 5, l: 7 }[size])), per = { s: 3, m: 5, l: 8 }[size];
    const t0 = dayKey(Date.now()), now = Date.now(); let total = 0, html = '';
    for (let i = 0; i < n; i++) {
      const a = t0 + i * D, b = a + D, d = new Date(a);
      const list = EVENTS.filter(e => +e.s < b && +e.e > a).sort((x, y) => isAllDay(y) - isAllDay(x) || x.s - y.s);
      total += list.length;
      const rows = list.slice(0, per).map(e => isAllDay(e)
        ? `<button class="dya tap" data-ev="${esc(e.id)}" style="--c:${col(e.acc)}">${esc(e.n)}</button>`
        : `<button class="dye tap${+e.e < now ? ' past' : +e.s <= now ? ' now' : ''}" data-ev="${esc(e.id)}"><i class="dot" style="background:${col(e.acc)}"></i><span class="num">${+e.s < a ? '…' : hm(e.s)}</span><b>${esc(e.n)}</b></button>`).join('');
      html += `<div class="dy${i === 0 ? ' today' : ''}${d.getDay() % 6 === 0 ? ' we' : ''}"><div class="dyh"><span>${i === 0 ? 'HOJE' : i === 1 && size === 'm' ? 'AMANHÃ' : d.toLocaleDateString('pt-BR', { weekday: 'short' }).replace('.', '').toUpperCase()}</span><b class="num">${d.getDate()}</b></div>
        ${rows || '<div class="dyf">livre</div>'}${list.length > per ? `<button class="dym tap" data-dyweek>+${list.length - per}</button>` : ''}</div>`;
    }
    wg.querySelector('.dysum').textContent = `${n} dias · ${total} compromisso${total === 1 ? '' : 's'}`;
    const g = wg.querySelector('.dyg'), k = html.replace(/ now| past/g, '') + Math.floor(now / MIN);
    if (g.dataset.k !== k) { g.dataset.k = k; g.innerHTML = html; }
  });
}

function notes() {
  document.querySelectorAll('.wg[data-type=notes]').forEach(wg => {
    const id = wg.dataset.wid, cfg = wcfg(id), items = (NOTES[id] || {}).items || [], l = wg.querySelector('.ntl');
    wg.querySelector('.ntt').textContent = (cfg.title || 'Notas').toUpperCase();
    const k = JSON.stringify(items); if (l.dataset.k === k) return; l.dataset.k = k;
    l.innerHTML = items.length ? items.map((it, i) => `<button class="nt${it.done ? ' done' : ''}" data-nt="${esc(id)}|${i}"><i class="ck"></i><span>${esc(it.t)}</span></button>`).join('') : '<div class="empty">Nada por aqui. Escreva abaixo e toque em OK.</div>';
    wg.querySelector('.ntclr').hidden = !items.some(it => it.done);
  });
}
function saveNote(id, items) {
  NOTES[id] = { items, at: Date.now() }; notes();
  if (!DEMO) api('PUT', 'api/notes/' + encodeURIComponent(id), { items }).catch(e => toast(e.message));
}
document.addEventListener('submit', e => {
  const f = e.target.closest('.ntf'); if (!f) return; e.preventDefault();
  const id = f.closest('.wg').dataset.wid, inp = f.querySelector('.nti'), t = inp.value.trim(); if (!t) return;
  const items = ((NOTES[id] || {}).items || []).slice(); if (items.length >= 60) return toast('No máximo 60 itens');
  items.push({ t }); inp.value = ''; saveNote(id, items);
});

const SVG_MU = {
  prev: '<svg viewBox="0 0 24 24" width="22" height="22" fill="currentColor"><path d="M6 5h2v14H6zM20 5v14L9 12z"/></svg>',
  next: '<svg viewBox="0 0 24 24" width="22" height="22" fill="currentColor"><path d="M16 5h2v14h-2zM4 5v14l11-7z"/></svg>',
  play: '<svg viewBox="0 0 24 24" width="26" height="26" fill="currentColor"><path d="M7 4v16l13-8z"/></svg>',
  pause: '<svg viewBox="0 0 24 24" width="26" height="26" fill="currentColor"><path d="M6 4h4v16H6zM14 4h4v16h-4z"/></svg>'
};
const mpos = () => !MUSIC ? 0 : Math.min(MUSIC.dur || 0, MUSIC.pos + (MUSIC.state === 'playing' ? (Date.now() - MUSIC.at) / 1000 : 0));
const msec = s => Math.floor(s / 60) + ':' + pad(Math.floor(s % 60));
function music() {
  document.querySelectorAll('.wg[data-type=music] .msb').forEach(b => {
    const k = MUSIC ? [MUSIC.track, MUSIC.artist, MUSIC.state, MUSIC.art, MUSIC.dur].join('|') : '';
    if (b.dataset.k !== k || !b.firstChild) {
      b.dataset.k = k;
      b.innerHTML = !MUSIC ? `<div class="hd" style="color:#4ade80">MÚSICA</div><div class="empty">Nada tocando no Spotify nem no Música.${DEMO ? '' : ' Para ver aqui, ligue Música em mirante setup → Coletor, no Mac.'}</div>`
        : `<div class="mrow">${MUSIC.art ? `<img class="mart" src="${esc(MUSIC.art)}" alt="">` : '<div class="mart ph">♪</div>'}<div class="minfo"><b>${esc(MUSIC.track)}</b><span>${esc(MUSIC.artist)}</span><small>${esc(MUSIC.app)}${MUSIC.pc ? ' · ' + esc(MUSIC.pc) : ''}</small></div></div>
          <div class="mprog"><i></i></div><div class="mtimes"><span class="mpos">0:00</span><span>${msec(MUSIC.dur || 0)}</span></div>
          <div class="mctl"><button data-mu="prev" aria-label="Anterior">${SVG_MU.prev}</button><button data-mu="playpause" class="pp" aria-label="${MUSIC.state === 'playing' ? 'Pausar' : 'Tocar'}">${MUSIC.state === 'playing' ? SVG_MU.pause : SVG_MU.play}</button><button data-mu="next" aria-label="Próxima">${SVG_MU.next}</button></div>`;
    }
    const p = b.querySelector('.mprog i'); if (p) { p.style.width = (MUSIC.dur ? mpos() / MUSIC.dur * 100 : 0) + '%'; b.querySelector('.mpos').textContent = msec(mpos()); }
  });
}

function parseZones(txt) {
  return String(txt || '').split(',').map(x => x.trim()).filter(Boolean).slice(0, 8).map(x => {
    const i = x.indexOf('='), tz = (i >= 0 ? x.slice(i + 1) : x).trim(), name = i >= 0 ? x.slice(0, i).trim() : tz.split('/').pop().replace(/_/g, ' ');
    let ok = true; try { new Intl.DateTimeFormat('pt-BR', { timeZone: tz }); } catch (e) { ok = false; }
    return { name, tz, ok };
  });
}
function zoneOffset(tz, d) {                                   // minutes ahead of this tablet
  const p = {}; new Intl.DateTimeFormat('en-US', { timeZone: tz, hourCycle: 'h23', year: 'numeric', month: 'numeric', day: 'numeric', hour: 'numeric', minute: 'numeric' }).formatToParts(d).forEach(x => { p[x.type] = +x.value; });
  return Math.round((Date.UTC(p.year, p.month - 1, p.day, p.hour, p.minute) - Date.UTC(d.getFullYear(), d.getMonth(), d.getDate(), d.getHours(), d.getMinutes())) / MIN);
}
function zones() {
  const d = new Date();
  document.querySelectorAll('.wg[data-type=zones] .znl').forEach(l => {
    const zs = parseZones(wcfg(l.closest('.wg').dataset.wid).zones);
    const html = zs.length ? zs.map(z => {
      if (!z.ok) return `<div class="zr"><span>${esc(z.name)}<small>fuso desconhecido</small></span><b>—</b></div>`;
      const off = zoneOffset(z.tz, d), t = new Date(+d + off * MIN), dd = t.getDate() !== d.getDate() ? (+t > +d ? ' · amanhã' : ' · ontem') : '';
      const h = off === 0 ? 'mesma hora' : (off > 0 ? '+' : '−') + br(String(Math.abs(off) / 60).replace(/(\.\d\d)\d+/, '$1')) + ' h';
      return `<div class="zr"><span>${esc(z.name)}<small>${h}${dd}</small></span><b class="num">${hm(t)}</b></div>`;
    }).join('') : '<div class="empty">Ajuste as cidades: segure o dedo no card.</div>';
    if (l.dataset.k !== html) { l.dataset.k = html; l.innerHTML = html; }
  });
}
if (DEMO) {
  EXT = [{ id: 'anthropic', name: 'Anthropic', url: 'https://status.claude.com', state: 'ok', desc: 'All Systems Operational', incidents: [], comps: [], at: t0 - MIN },
    { id: 'openai', name: 'OpenAI', url: 'https://status.openai.com', state: 'minor', desc: 'Partially Degraded Service', incidents: [{ name: 'Lentidão na API de respostas', impact: 'minor', status: 'monitoring', updated: t0 - 22 * MIN }], comps: ['Responses API'], at: t0 - MIN },
    { id: 'github', name: 'GitHub', url: 'https://www.githubstatus.com', state: 'ok', desc: 'All Systems Operational', incidents: [], comps: [], at: t0 - MIN }];
  MUSIC = { app: 'Spotify', pc: 'Mac mini', state: 'playing', track: 'Faixa de exemplo', artist: 'Banda de exemplo', album: 'Álbum', art: '', pos: 74, dur: 214, at: t0 };
  BATS = [{ name: 'Mouse sem fio', kind: 'mouse', level: 64, pc: 'Mac mini' }, { name: 'Teclado', kind: 'keyboard', level: 18, pc: 'Mac mini' },
    { name: 'Fones', kind: 'headset', level: 79, parts: [{ name: 'E', level: 82 }, { name: 'D', level: 79 }, { name: 'estojo', level: 45, charging: true }], pc: 'Mac mini' },
    { name: 'Controle', kind: 'gamepad', level: 32, charging: true, pc: 'servidor' }];
  NOTES = { 'w-notes': { items: [{ t: 'Revisar o PR do checkout' }, { t: 'Responder o e-mail do cliente', done: true }, { t: 'Subir a versão 2.4' }], at: t0 } };
}

/* ---------- battery of the wireless peripherals ---------- */
const BAT_ICON = { mouse: 'mouse', keyboard: 'keyboard', trackpad: 'touchpad', headset: 'headphones', gamepad: 'gamepad-2', speaker: 'speaker', pen: 'pencil', watch: 'watch', phone: 'smartphone' };
const batLow = b => b.low || 20;
const batColor = b => b.charging ? 'var(--green)' : b.level <= batLow(b) ? 'var(--red)' : b.level <= batLow(b) + 15 ? 'var(--amber)' : 'var(--green)';
function batteries() {
  const pcsN = new Set(BATS.map(b => b.pc)).size, out = b => !b.charging && b.level <= batLow(b);
  const list = BATS.slice().sort((a, b) => out(b) - out(a) || a.name.localeCompare(b.name));   // what needs charging first
  const html = list.length ? list.map(b => {
    const sub = [(b.parts || []).map(p => `${p.name} ${p.level}%${p.charging ? ' (carregando)' : ''}`).join(' · '), b.charging ? 'carregando' : out(b) ? 'hora de carregar' : '', pcsN > 1 ? b.pc : ''].filter(Boolean).join(' · ');
    return `<div class="pbr" style="--b:${batColor(b)}"><i data-lucide="${BAT_ICON[b.kind] || 'bluetooth'}"></i><span class="pbn"><b>${esc(b.name)}${b.charging ? '<i data-lucide="zap"></i>' : ''}</b>${sub ? `<small>${esc(sub)}</small>` : ''}</span>
      <span class="pbb"><i style="width:${b.level}%"></i></span><b class="pbv num">${b.level}%</b></div>`;
  }).join('') : '<div class="empty">Nenhum periférico sem fio com bateria ligado agora.</div>';
  let fresh = false;
  document.querySelectorAll('.wg[data-type=batteries] .pbl').forEach(l => { if (l.dataset.k !== html) { l.dataset.k = html; l.innerHTML = html; fresh = true; } });
  if (fresh) icons();
}
// warns once at the low level and once at half of it; charging (or a new battery) starts over. The warnings given are
// kept in the tablet, so a reload does not repeat them.
const BAT_SLOT = 'mirante.bat.v1';
let batSaid = (() => { try { return JSON.parse(localStorage.getItem(BAT_SLOT)) || {}; } catch (e) { return {}; } })();
function batteryWarn() {
  if (NIGHT || !LAYOUT.pages.some(p => (p.cols || []).some(c => c.items.some(w => w.type === 'batteries')))) return;
  const before = JSON.stringify(batSaid);
  BATS.forEach(b => {
    const k = b.machine + '/' + b.name, low = batLow(b), step = b.charging || b.level > low ? 0 : b.level > low / 2 ? 1 : 2;
    if (step > (batSaid[k] || 0)) { batSaid[k] = step; if (PREF.sndBat) play('bat'); toast(`Bateria fraca: ${b.name} com ${b.level}%`); }
    else if (b.charging || b.level > low + 5) delete batSaid[k];
  });
  const after = JSON.stringify(batSaid);
  if (after !== before) try { localStorage.setItem(BAT_SLOT, after); } catch (e) {}
}

/* ---------- services: Docker, CI and the sites the server checks ---------- */
let SERVICES = [];
const SVC = { fail: ['var(--red)', 'com problema'], warn: ['var(--amber)', 'instável'], run: ['var(--blue)', 'rodando'], ok: ['var(--green)', 'ok'], off: ['var(--dim)', 'parado'] };
const svOrder = { fail: 0, warn: 1, run: 2, ok: 3, off: 4 };
const svName = s => s.kind === 'docker' ? 'Docker · ' + s.pc : s.name;
if (DEMO) {                                                   // sample data, fictional
  const h0 = new Date(t0); h0.setMinutes(0, 0, 0);
  WX = { place: 'Cidade de exemplo', temp: 27.4, feels: 29, code: 2, day: true, max: 31, min: 19, rain: 40, at: t0 - 4 * MIN,
    tomorrow: { code: 81, max: 29, min: 20, rain: 70 }, hours: Array.from({ length: 13 }, (_, i) => ({ at: +h0 + i * H, temp: 27 + Math.round(Math.sin(i / 3) * 3), rain: [10, 10, 20, 40, 60, 40, 20, 10, 10, 5, 5, 5, 10][i], code: [2, 2, 3, 80, 81, 80, 3, 2, 1, 0, 0, 0, 1][i] })) };
  SERVICES = [
    { key: 'mac:docker', kind: 'docker', name: 'Docker', pc: 'Mac mini', state: 'ok', detail: '3 rodando', at: t0, items: [{ name: 'api-postgres-1', state: 'ok', detail: 'Up 2 days (healthy) · postgres:17' }, { name: 'api-redis-1', state: 'ok', detail: 'Up 2 days · redis:7' }, { name: 'otel-collector', state: 'ok', detail: 'Up 5 hours · otel/opentelemetry-collector' }] },
    { key: 'linux:docker', kind: 'docker', name: 'Docker', pc: 'servidor', state: 'fail', detail: '1 com problema · 4 rodando', at: t0, items: [{ name: 'worker-relatorios', state: 'fail', detail: 'Exited (1) 12 minutes ago · relatorios:latest' }, { name: 'nginx', state: 'ok', detail: 'Up 34 days · nginx:1.27' }] },
    { key: 'mac:ci:exemplo/api-pagamentos', kind: 'ci', name: 'api-pagamentos', pc: 'Mac mini', state: 'ok', detail: 'CI passou · main', url: 'https://github.com', at: t0, since: t0 - 25 * MIN, items: [{ name: 'Retentativas no consumidor da fila', state: 'ok', detail: 'CI · main' }] },
    { key: 'mac:ci:exemplo/site-redesign', kind: 'ci', name: 'site-redesign', pc: 'Mac mini', state: 'run', detail: 'Deploy rodando · feat/nova-home', url: 'https://github.com', at: t0, since: t0 - 3 * MIN, items: [{ name: 'Nova home', state: 'run', detail: 'Deploy · feat/nova-home' }] },
    { key: 'http:site', kind: 'http', name: 'site', state: 'ok', detail: 'HTTP 200 · 312 ms', url: 'https://example.com', at: t0, since: t0 - 3 * D },
    { key: 'http:api', kind: 'http', name: 'api', state: 'ok', detail: 'HTTP 200 · 188 ms', url: 'https://example.com/health', at: t0, since: t0 - 3 * D }
  ];
}
if (DEMO) {
  const pr = (repo, number, title, extra, m) => Object.assign({ repo: 'exemplo/' + repo, number, title, url: `https://github.com/exemplo/${repo}/pull/${number}`, updated: t0 - m * MIN }, extra);
  GH = { login: 'voce', at: t0 - 2 * MIN, reviewsN: 2, mineN: 3, issuesN: 2, notifsN: 3,
    reviews: [pr('api-pagamentos', 412, 'Retentativas com backoff no consumidor da fila', { author: 'ana-dev' }, 18), pr('site-redesign', 87, 'Novo cabeçalho com busca', { author: 'carla-front' }, 95)],
    mine: [pr('api-pagamentos', 409, 'Logs estruturados no checkout', { ci: 'success', review: 'approved' }, 40), pr('mobile-app', 233, 'Tela de extrato com filtros', { ci: 'failure', review: 'changes' }, 130), pr('site-redesign', 85, 'Rodapé novo', { ci: 'pending', draft: true }, 6)],
    issues: [{ repo: 'exemplo/api-pagamentos', number: 398, title: 'Timeout no webhook do banco às 18h', url: 'https://github.com/exemplo/api-pagamentos/issues/398', labels: ['bug', 'prioridade'], updated: t0 - 3 * H },
      { repo: 'exemplo/mobile-app', number: 221, title: 'Modo escuro no Android', url: 'https://github.com/exemplo/mobile-app/issues/221', labels: ['melhoria'], updated: t0 - 26 * H }],
    notifs: [{ repo: 'exemplo/api-pagamentos', title: 'Retentativas com backoff no consumidor da fila', url: 'https://github.com/exemplo/api-pagamentos/pull/412', kind: 'PullRequest', reason: 'review_requested', updated: t0 - 18 * MIN },
      { repo: 'exemplo/mobile-app', title: 'Tela de extrato com filtros', url: 'https://github.com/exemplo/mobile-app/pull/233', kind: 'PullRequest', reason: 'comment', updated: t0 - 50 * MIN },
      { repo: 'exemplo/infra', title: 'v2.4.0', url: 'https://github.com/exemplo/infra', kind: 'Release', reason: 'subscribed', updated: t0 - 5 * H }] };
  VALS = { vendas: { text: '1284', num: 1284, at: t0 - 3 * MIN, from: '', hist: [620, 700, 690, 810, 905, 880, 990, 1040, 1120, 1180, 1230, 1284] },
    'ultima-tarefa': { text: 'api-pagamentos 14:32 · Os testes passaram e o PR #42 está aberto.', at: t0 - 6 * MIN, from: '' },
    deploy: { text: 'v2.4.0 em produção', at: t0 - 40 * MIN, from: '' } };
}
function services() {
  const box = $('svc');
  if (!SERVICES.length) { box.hidden = true; return; }
  box.hidden = false;
  const list = SERVICES.slice().sort((a, b) => svOrder[a.state] - svOrder[b.state] || svName(a).localeCompare(svName(b)));
  const bad = list.filter(s => s.state === 'fail').length, warn = list.filter(s => s.state === 'warn').length;
  const quiet = list.filter(s => s.state === 'ok' || s.state === 'off'), ok = quiet.filter(s => s.state === 'ok').length;
  $('svsum').textContent = bad || warn ? '' : ok === list.length ? `todos ok` : `${ok} de ${list.length} ok`;
  $('svlist').innerHTML = list.filter(s => !quiet.includes(s)).map(s => `<button class="sv ${s.state}" data-sv="${esc(s.key)}"><i class="dot" style="background:${SVC[s.state][0]}"></i>${esc(svName(s))}</button>`).join('') +
    (quiet.length ? `<span class="svdots">${quiet.map(s => `<i class="dot${s.state === 'ok' ? ' on' : ''}" title="${esc(svName(s))}"></i>`).join('')}</span>` : '');
}
function svAllSheet() {
  const list = SERVICES.slice().sort((a, b) => svOrder[a.state] - svOrder[b.state] || svName(a).localeCompare(svName(b)));
  return { html: `<div class="who">Docker, CI e sites</div><h3>Serviços</h3><p class="lead">${list.filter(s => s.state === 'ok').length} de ${list.length} ok · toque em um para ver o detalhe</p>
    ${list.map(s => `<button class="ss tap" data-sv="${esc(s.key)}"><i class="dot" style="background:${SVC[s.state][0]}"></i><i data-lucide="${s.kind === 'docker' ? 'container' : s.kind === 'ci' ? 'git-branch' : 'globe'}" style="width:18px;height:18px;color:var(--mute)"></i>
      <span class="p">${esc(svName(s))}<small>${esc(s.detail || SVC[s.state][1])}</small></span><span class="a" style="color:${SVC[s.state][0]}">${SVC[s.state][1]}</span></button>`).join('')}
    <p class="note" style="margin-top:10px">Os sites são vigiados pelo servidor a cada minuto; o Docker e o CI, pelo agente de cada computador. Para mudar a lista: <code>mirante setup</code> → Sites vigiados (no servidor) e → Coletor (em cada computador).</p>`, after: icons };
}
function svSheet(key) {
  const s = SERVICES.find(x => x.key === key); if (!s) return null;
  const kind = { docker: 'Containers Docker', ci: 'GitHub Actions', http: 'Site vigiado pelo servidor' }[s.kind];
  const where = s.kind === 'http' ? 'servidor' : s.pc;
  return { html: `<div class="who"><i class="dot" style="background:${SVC[s.state][0]}"></i>${esc(kind)} · ${esc(where)}</div>
    <h3>${esc(svName(s))}</h3><p class="lead" style="color:${SVC[s.state][0]}">${esc(s.detail || SVC[s.state][1])}</p>
    <div class="box"><dl class="kv"><dt>Situação</dt><dd>${cap(SVC[s.state][1])}${s.since ? ' · ' + (s.kind === 'ci' ? 'começou' : 'desde') + ' há ' + dur(Math.max(MIN, Date.now() - s.since)) : ''}</dd>
      <dt>Lido</dt><dd>${Date.now() - s.at < MIN ? 'agora' : 'há ' + ago(Date.now() - s.at)}</dd>${s.url && s.kind !== 'docker' ? `<dt>Endereço</dt><dd>${esc(s.url.replace(/^https?:\/\//, ''))}</dd>` : ''}</dl></div>
    ${(s.items || []).length ? `<h5>${s.kind === 'docker' ? 'CONTAINERS' : 'ÚLTIMA EXECUÇÃO'}</h5><div class="svitems">${s.items.map(it => `<div><i class="dot" style="background:${SVC[it.state] ? SVC[it.state][0] : 'var(--dim)'}"></i><b>${esc(it.name)}</b><small>${esc(it.detail)}</small></div>`).join('')}</div>` : ''}
    ${s.kind === 'docker' ? '<p class="note" style="margin-top:14px">Mostra os containers rodando e os que pararam com erro nas últimas 24 horas.</p>' : ''}
    ${s.url && s.kind !== 'docker' ? `<div class="foot"><a href="${esc(s.url)}" target="_blank" rel="noopener">Abrir aqui no tablet</a><span style="margin-right:auto"></span>${s.kind === 'ci' ? `<button class="btn allow" data-svopen="${esc(s.key)}">Abrir no Mac</button>` : ''}</div>` : ''}` };
}

/* ---------- sounds, flash and preferences (kept on this tablet) ---------- */
const PREFS_SLOT = 'mirante.prefs.v1';
const PREF = Object.assign({ snd: true, sndDone: true, sndMeet: true, sndSvc: true, sndGh: true, sndBat: true, night: true, nFrom: '22:00', nTo: '07:00', idle: 0 }, (() => { try { return JSON.parse(localStorage.getItem(PREFS_SLOT) || '{}'); } catch (e) { return {}; } })());
const savePref = () => { try { localStorage.setItem(PREFS_SLOT, JSON.stringify(PREF)); } catch (e) {} };
let actx = null;
// iOS: sound from a page needs a real gesture (touchend/click; pointerdown on touch does not count), and Web Audio
// follows the silent mode unless the audio session says it is playback, like a video.
function unlockAudio() {
  try { if (navigator.audioSession && navigator.audioSession.type !== 'playback') navigator.audioSession.type = 'playback'; } catch (e) {}
  if (!actx) { const C = window.AudioContext || window.webkitAudioContext; if (!C) return null; actx = new C(); }
  if (actx.state !== 'running') {
    const b = actx.createBuffer(1, 1, 22050), src = actx.createBufferSource();   // a silent sample inside the gesture
    src.buffer = b; src.connect(actx.destination); src.start(0);
    return actx.resume().catch(() => {});
  }
  return Promise.resolve();
}
['touchend', 'click', 'keydown'].forEach(ev => document.addEventListener(ev, unlockAudio, { passive: true }));
document.addEventListener('visibilitychange', () => { if (!document.hidden && actx && actx.state !== 'running') actx.resume().catch(() => {}); });
const SOUNDS = {
  ap: [[880, 0, .3, .28], [1318.5, .14, .45, .24], [880, .62, .3, .28], [1318.5, .76, .55, .24]],
  done: [[659.25, 0, .35, .12], [987.77, .12, .5, .1]],
  meet: [[523.25, 0, .55, .16], [659.25, .18, .55, .14], [783.99, .36, .8, .13]],
  down: [[493.88, 0, .35, .2], [369.99, .22, .7, .2]],
  bat: [[659.25, 0, .3, .13], [523.25, .16, .5, .13]],
  gh: [[587.33, 0, .3, .13], [783.99, .11, .3, .12], [1174.66, .22, .5, .1]]
};
function play(name) {
  if (!actx) return false;
  if (actx.state !== 'running') { actx.resume().then(() => { if (actx.state === 'running') tones(name); }).catch(() => {}); return false; }
  tones(name); return true;
}
function tones(name) {
  const t = actx.currentTime + .03;
  SOUNDS[name].forEach(([f, s, d, g]) => {
    const o = actx.createOscillator(), v = actx.createGain();
    o.type = 'sine'; o.frequency.value = f;
    v.gain.setValueAtTime(0, t + s); v.gain.linearRampToValueAtTime(g, t + s + .02); v.gain.exponentialRampToValueAtTime(.0001, t + s + d);
    o.connect(v); v.connect(actx.destination); o.start(t + s); o.stop(t + s + d + .05);
  });
}
function flash(color) {
  const f = $('flash'); f.style.setProperty('--fc', color || 'rgba(248,113,113,.9)');
  f.classList.remove('go'); void f.offsetWidth; f.classList.add('go');
}
let primed = false, doneAt = 0;
const seenAp = new Map(), prevSt = new Map(), prevSvc = new Map(), meetWarned = new Set();
const seenQ = new Set(), seenRev = new Set(), prevExt = new Map(); let ghPrimed = false;
function notify() {                                            // compares the new snapshot with the last one
  const now = Date.now();
  APPROVALS.forEach(a => { if (!seenAp.has(a.id)) { seenAp.set(a.id, { at: now, again: false }); if (primed) { if (PREF.snd) play('ap'); flash(); wakeUp(); } } });
  for (const id of [...seenAp.keys()]) if (!APPROVALS.some(a => a.id === id)) seenAp.delete(id);
  SESSIONS.forEach(s => {
    if (s.question && !seenQ.has(s.id + s.question)) { seenQ.add(s.id + s.question); if (primed) { if (PREF.snd) play('ap'); flash(); wakeUp(); toast(`${s.proj}: ${s.question}`); } }
    if (primed && prevSt.get(s.id) === 'work' && s.st === 'done' && now - doneAt > 8000) { doneAt = now; if (PREF.sndDone) play('done'); flash('rgba(96,165,250,.8)'); }
    prevSt.set(s.id, s.st);
  });
  SERVICES.forEach(s => {
    const p = prevSvc.get(s.key);
    if (primed && p && p !== 'fail' && s.state === 'fail') { if (PREF.sndSvc) play('down'); toast(`${svName(s)} com problema: ${s.detail}`); }
    prevSvc.set(s.key, s.state);
  });
  EXT.forEach(x => { const p = prevExt.get(x.id); if (primed && p === 'ok' && (x.state === 'minor' || x.state === 'major')) { if (PREF.sndSvc) play('down'); toast(`${x.name}: ${x.incidents.length ? x.incidents[0].name : ST_T[x.state][1]}`); } prevExt.set(x.id, x.state); });
  batteryWarn();
  if (GH && GH.login) {
    const onScreen = LAYOUT.pages.some(p => (p.cols || []).some(c => c.items.some(w => w.type === 'gh-reviews')));
    GH.reviews.forEach(it => { if (!seenRev.has(it.url)) { seenRev.add(it.url); if (ghPrimed && onScreen) { if (PREF.sndGh) play('gh'); toast(`PR para revisar: ${it.repo.split('/')[1]} #${it.number} · ${it.title}`); } } });
    ghPrimed = true;
  }
  primed = true;
}
function remind() {                                            // every second: pending approvals and meetings about to start
  const now = Date.now();
  APPROVALS.forEach(a => { const s = seenAp.get(a.id); if (s && !s.again && now - s.at > 2 * MIN) { s.again = true; if (PREF.snd) play('ap'); flash(); } });
  const nxt = EVENTS.find(e => +e.s > now);
  if (nxt && nxt.s - now <= 2 * MIN && !meetWarned.has(nxt.id)) {
    meetWarned.add(nxt.id);
    if (PREF.sndMeet) play('meet');
    flash('rgba(96,165,250,.85)'); wakeUp(); toast(`${nxt.n} começa em ${Math.max(1, Math.ceil((nxt.s - now) / MIN))} min`);
  }
}

/* ---------- night mode: a dim clock when nobody is looking ---------- */
let lastTouch = Date.now(), NIGHT = false, nightForce = false;
['pointerdown', 'keydown', 'input'].forEach(n => document.addEventListener(n, () => { lastTouch = Date.now(); }, { capture: true, passive: true }));
const mins = s => { const [h, m] = String(s).split(':').map(Number); return (h || 0) * 60 + (m || 0); };
function inNightWindow() {
  const d = new Date(), n = d.getHours() * 60 + d.getMinutes(), a = mins(PREF.nFrom), b = mins(PREF.nTo);
  return a === b ? false : a < b ? n >= a && n < b : n >= a || n < b;
}
function wakeUp() { lastTouch = Date.now(); nightForce = false; if (NIGHT) setNight(false); }
function setNight(on) {
  NIGHT = on; $('night').hidden = !on; document.body.classList.toggle('sleeping', on);
  if (on) { closeSheet(); nightTick(true); }
}
function nightWanted() {
  if (APPROVALS.length || MEET.on || typingIn(document.body)) return false;
  if (nightForce) return true;
  if (!PREF.night) return false;
  const idle = Date.now() - lastTouch;
  return (inNightWindow() && idle > 2 * MIN) || (PREF.idle > 0 && idle > PREF.idle * MIN);
}
let nightMove = 0;
function nightTick(force) {
  const want = nightWanted();
  if (want !== NIGHT) setNight(want);
  if (!NIGHT) return;
  const d = new Date(), now = +d;
  $('ntime').textContent = hm(d);
  $('ndate').textContent = cap(d.toLocaleDateString('pt-BR', { weekday: 'long', day: 'numeric', month: 'long' }));
  const nxt = EVENTS.find(e => +e.s > now), tom = dayKey(now) + D;
  $('nnext').innerHTML = nxt && nxt.s - now < 18 * H ? `<i class="dot" style="background:${col(nxt.acc)}"></i>${dayKey(nxt.s) === tom ? 'Amanhã' : 'Hoje'} ${hm(nxt.s)} · ${esc(nxt.n)}` : 'Nada na agenda até amanhã';
  const wxh = WX ? `<i data-lucide="${wxIcon(WX.code, WX.day)}"></i>${deg(WX.temp)} agora${WX.tomorrow ? ` · amanhã ↑${deg(WX.tomorrow.max)} ↓${deg(WX.tomorrow.min)}${WX.tomorrow.rain >= 30 ? ', chuva ' + WX.tomorrow.rain + '%' : ''}` : ''}` : '';
  if ($('nwx').dataset.h !== wxh) { $('nwx').dataset.h = wxh; $('nwx').innerHTML = wxh; icons(); }
  const work = SESSIONS.filter(s => s.st === 'work').length;
  $('nwork').textContent = work ? `${work} ${work === 1 ? 'sessão trabalhando' : 'sessões trabalhando'}` : '';
  if (force || now - nightMove > 60000) {                    // shift a little every minute so nothing burns in
    nightMove = now; $('nbox').style.transform = `translate(${Math.round((Math.random() - .5) * 60)}px,${Math.round((Math.random() - .5) * 40)}px)`;
    icons();
  }
}

/* ---------- settings sheet ---------- */
const ANDROID = /Android/i.test(navigator.userAgent);
const IOS = /iPad|iPhone/.test(navigator.userAgent) || (/Macintosh/.test(navigator.userAgent) && 'ontouchend' in document);
const STANDALONE = window.navigator.standalone === true || (window.matchMedia && matchMedia('(display-mode: standalone)').matches);
function setSheet() {
  const ck = (k, t, sub) => `<label class="pref"><span>${t}${sub ? `<small>${sub}</small>` : ''}</span><input type="checkbox" data-pref="${k}"${PREF[k] ? ' checked' : ''}></label>`;
  const times = Array.from({ length: 48 }, (_, i) => pad(Math.floor(i / 2)) + ':' + (i % 2 ? '30' : '00'));
  const sel = (k, arr) => `<select data-pref="${k}">${arr.map(([v, n]) => `<option value="${v}"${String(PREF[k]) === String(v) ? ' selected' : ''}>${n}</option>`).join('')}</select>`;
  return { html: `<div class="who">Ajustes deste tablet</div><h3>Avisos e modo noite</h3>
    <div class="box hint" style="display:flex;align-items:center;gap:14px"><p style="margin:0;flex:1"><b>Arrumar a tela</b><br>Mover, aumentar, tirar e pôr widgets, páginas e colunas. Também dá para segurar o dedo num card.</p><button class="btn ghost" data-editlayout>Editar a tela</button></div>
    ${STANDALONE ? '' : ANDROID ? `<div class="box hint"><b>Instale como app</b><p>No Chrome, toque no menu <b>⋮</b> e em <b>Instalar app</b> (ou <b>Adicionar à tela inicial</b>). O Mirante abre em tela cheia, sem as barras do navegador.</p></div>` : `<div class="box hint"><b>Instale na Tela de Início</b><p>No Safari, toque em <b>Compartilhar</b> (o quadrado com a seta, ao lado do endereço) e depois em <b>Adicionar à Tela de Início</b>. O Mirante abre em tela cheia, sem as barras do Safari. Na primeira vez ele pede um novo pareamento: gere um código na página de configuração (<code>mirante setup</code>) ou com <code>mirante pair</code> no servidor.</p></div>`}
    ${window.isSecureContext ? '' : `<div class="box hint"><b>A tela não fica acesa sozinha</b><p>Sem HTTPS o navegador não deixa o Mirante manter a tela ligada. Desligue o bloqueio automático nos ajustes do tablet (no iPad: Ajustes → Tela e Brilho → Bloqueio Automático → Nunca).</p></div>`}
    <h5>SONS</h5><div class="box prefs">
      ${ck('snd', 'Pedido de autorização', 'toca, pisca a tela e repete depois de 2 minutos')}
      ${ck('sndDone', 'Sessão terminou', 'quando uma sessão de IA para e é a sua vez')}
      ${ck('sndMeet', 'Reunião começando', '2 minutos antes de cada compromisso')}
      ${ck('sndSvc', 'Serviço com problema', 'quando um site, o CI, um container ou um serviço externo (Status externo) cai')}
      ${ck('sndGh', 'PR para revisar', 'quando pedem a sua revisão no GitHub (com o widget na tela)')}
      ${ck('sndBat', 'Bateria fraca', 'quando um periférico chega a 20% e a 10% (com o widget Baterias na tela)')}
      <div class="foot" style="margin:6px 0 0"><small>O tablet só toca som depois de um toque na tela, e não toca com o Mirante fechado ou a tela bloqueada.</small><button class="btn ghost" data-test>Testar som</button></div></div>
    <h5>MODO NOITE</h5><div class="box prefs">
      ${ck('night', 'Relógio escuro à noite', 'some sozinho com pedido de autorização, reunião ou um toque')}
      <label class="pref"><span>Das</span>${sel('nFrom', times.map(t => [t, t]))}</label>
      <label class="pref"><span>Até</span>${sel('nTo', times.map(t => [t, t]))}</label>
      <label class="pref"><span>Também de dia, sem uso por<small>o painel fica escuro até alguém tocar</small></span>${sel('idle', [[0, 'nunca'], [15, '15 min'], [30, '30 min'], [60, '1 hora'], [120, '2 horas']])}</label>
      <div class="foot" style="margin:6px 0 0"><small>O brilho da tela continua o mesmo: o tablet não deixa uma página mudar o brilho.</small><button class="btn ghost" data-nightnow>Ver agora</button></div></div>` };
}
document.addEventListener('change', e => {
  const k = e.target.dataset && e.target.dataset.pref; if (!k) return;
  PREF[k] = e.target.type === 'checkbox' ? e.target.checked : k === 'idle' ? +e.target.value : e.target.value;
  savePref();
});
$('night').addEventListener('click', () => { wakeUp(); });

/* ---------- layout: pages of widgets, built from the server's layout.json ---------- */
// the catalog matches internal/model/layout.go (a Go test checks the types)
const REPOS_F = { key: 'repos', label: 'Só estes repositórios (opcional)', ph: 'dono/repo, dono/*' };
const GH_HEAD = { reviews: 'REVISÕES', mine: 'MEUS PRS', issues: 'ISSUES', notifs: 'NOTIFICAÇÕES' };
const ghHTML = k => `<div class="card grow ghw" data-ghw="${k}"><div class="hd ghh">${GH_ICON}GITHUB · ${GH_HEAD[k]}<small class="ghn"></small></div><div class="list ghl"></div></div>`;
const GH_ICON = '<svg viewBox="0 0 16 16" width="15" height="15" fill="currentColor" aria-hidden="true"><path d="M8 0a8 8 0 0 0-2.53 15.59c.4.07.55-.17.55-.38v-1.33c-2.23.48-2.7-1.07-2.7-1.07-.36-.93-.89-1.17-.89-1.17-.73-.5.05-.49.05-.49.8.06 1.23.83 1.23.83.71 1.23 1.87.87 2.33.66.07-.52.28-.87.5-1.07-1.78-.2-3.65-.89-3.65-3.96 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.22 2.2.82a7.6 7.6 0 0 1 4 0c1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.28.82 2.15 0 3.08-1.87 3.76-3.66 3.96.29.25.54.74.54 1.49v2.2c0 .21.15.46.55.38A8 8 0 0 0 8 0z"/></svg>';
const WIDGETS = {
  clock: { name: 'Relógio', sizes: ['m'], def: 'm', html: () => `<div class="clock"><div class="status" id="status"></div><div class="time num" id="time">--:--</div><div class="date" id="date"></div><button class="wx" id="wx" hidden aria-label="Previsão do tempo"></button></div>` },
  meeting: { name: 'Próxima reunião', sizes: ['m'], def: 'm', html: () => `<div class="card next tap" id="next" role="button" tabindex="0"></div>` },
  agenda: { name: 'Agenda', sizes: ['s', 'm', 'l'], def: 'l', html: () => `<div class="card grow agc"><div class="hd tap" id="agHead" role="button" tabindex="0" style="color:var(--blue)">AGENDA <small>semana</small><span class="more">›</span></div><div class="list ag" id="agenda"></div><div class="legend" id="legend"></div></div>` },
  approvals: { name: 'Autorizações', sizes: ['m'], def: 'm', fixed: true, html: () => `<div id="approval"></div>` },
  services: { name: 'Serviços', sizes: ['m'], def: 'm', html: () => `<div class="card svc tap" id="svc" role="button" tabindex="0" hidden><span class="svh">SERVIÇOS</span><div class="svlist" id="svlist"></div><small id="svsum"></small></div>` },
  sessions: { name: 'Sessões de IA', sizes: ['s', 'm', 'l'], def: 'l', multi: true, fields: [{ key: 'title', label: 'Título (opcional)', ph: 'Clientes' }, { key: 'projects', label: 'Só estes projetos (opcional; * e ! para tirar)', ph: 'api-*, app-receitas, !teste-*' }, { key: 'tools', label: 'Só estes provedores (opcional)', ph: 'claude, codex' }, { key: 'pcs', label: 'Só estes computadores (opcional)', ph: 'Mac mini' }],
    html: () => `<div class="card grow"><div class="hd" style="color:var(--claude);margin-bottom:2px;min-height:26px"><span class="sst">SESSÕES</span><span class="jumpw"></span></div><div class="ssum"></div><div class="list ssl"></div></div>` },
  limits: { name: 'Limites de uso', sizes: ['m'], def: 'm', html: () => `<div class="card"><div class="hd">LIMITES <button class="info" data-info="limits" aria-label="Como ler os limites"><i data-lucide="info"></i></button><small style="margin-left:auto" id="upd"></small></div><div class="brand" id="brand"></div><div class="lim" id="limits"></div><div class="limleg"><i class="u"></i>usado <i class="t"></i>tempo da janela que já passou</div></div>` },
  computers: { name: 'Computadores', sizes: ['m', 'l'], def: 'l', html: () => `<div class="pcs" id="pcs"></div>` },
  'gh-reviews': { name: 'GitHub · revisões', sizes: ['s', 'm', 'l'], def: 'm', fields: [REPOS_F], html: () => ghHTML('reviews') },
  'gh-prs': { name: 'GitHub · meus PRs', sizes: ['s', 'm', 'l'], def: 'm', fields: [REPOS_F], html: () => ghHTML('mine') },
  'gh-issues': { name: 'GitHub · issues', sizes: ['s', 'm', 'l'], def: 'm', fields: [REPOS_F], html: () => ghHTML('issues') },
  'gh-notifs': { name: 'GitHub · notificações', sizes: ['s', 'm', 'l'], def: 'm', fields: [REPOS_F], html: () => ghHTML('notifs') },
  value: { name: 'Valor (webhook)', sizes: ['s', 'm'], def: 's', multi: true, fields: [{ key: 'key', label: 'Nome do valor', ph: 'vendas', req: true }, { key: 'label', label: 'Título (opcional)', ph: 'Vendas hoje' }, { key: 'unit', label: 'Unidade (opcional)', ph: 'R$, %, ms' }],
    html: () => `<div class="card val"><div class="hd vl"></div><div class="vrow"><b class="vv num">—</b><span class="vu"></span></div><div class="vsp"></div><small class="va"></small></div>` },
  status: { name: 'Status externo', sizes: ['s', 'm'], def: 'm', fields: [{ key: 'providers', label: 'Serviços (vazio: Anthropic, OpenAI e GitHub)', ph: 'anthropic, openai, github, cloudflare, vercel, supabase, npm' }],
    html: () => `<div class="card stx"><div class="hd" style="color:var(--teal)">STATUS EXTERNO<small class="stsum"></small></div><div class="stl"></div></div>` },
  days: { name: 'Calendário por dias', sizes: ['s', 'm', 'l'], def: 'm', fields: [{ key: 'days', label: 'Quantos dias (vazio: 3, 5 ou 7, pelo tamanho)', ph: '7' }],
    html: () => `<div class="card grow dys"><div class="hd tap" data-dyweek role="button" tabindex="0" style="color:var(--blue)">CALENDÁRIO<small class="dysum"></small><span class="more">›</span></div><div class="dyg"></div></div>` },
  pomodoro: { name: 'Pomodoro', sizes: ['s', 'm'], def: 'm', fields: [{ key: 'focus', label: 'Minutos de foco', ph: '25' }, { key: 'pause', label: 'Minutos de pausa', ph: '5' }],
    html: () => `<div class="card pomo"><div class="hd pmh">POMODORO<small class="pmr"></small><button class="pmset" data-pmset aria-label="Ajustar o pomodoro">ajustar</button></div><button class="pmt num" data-pmset aria-label="Ajustar o pomodoro">25:00</button><div class="pmbar"><i></i></div><div class="pmb"></div></div>` },
  notes: { name: 'Notas', sizes: ['s', 'm', 'l'], def: 'm', multi: true, fields: [{ key: 'title', label: 'Título (opcional)', ph: 'Hoje' }],
    html: () => `<div class="card grow nts"><div class="hd ntt"></div><div class="list ntl"></div><form class="ntf"><input class="nti" maxlength="200" placeholder="Adicionar…" enterkeyhint="done" autocomplete="off"><button type="button" class="ntclr" data-ntclr>Limpar feitos</button></form></div>` },
  batteries: { name: 'Baterias', sizes: ['s', 'm'], def: 'm', html: () => `<div class="card pbs"><div class="hd" style="color:var(--green)">BATERIAS</div><div class="pbl"></div></div>` },
  music: { name: 'Música tocando', sizes: ['s', 'm'], def: 'm', html: () => `<div class="card mus"><div class="msb"></div></div>` },
  zones: { name: 'Relógios do mundo', sizes: ['s', 'm'], def: 's', multi: true, fields: [{ key: 'zones', label: 'Cidades (Nome=fuso, separadas por vírgula)', ph: 'Lisboa=Europe/Lisbon, Nova York=America/New_York', req: true }],
    html: () => `<div class="card zn"><div class="hd" style="color:var(--blue)">RELÓGIOS</div><div class="znl"></div></div>` }
};
const WDESC = { batteries: 'A carga do mouse, do teclado, do fone e dos outros periféricos sem fio, com aviso quando acaba', days: 'Os próximos dias lado a lado, com os compromissos de cada um', clock: 'Hora, data, clima e o resumo do que precisa de você', meeting: 'A reunião que está acontecendo ou a próxima, com os controles', agenda: 'Compromissos de hoje e dos próximos dias',
  approvals: 'Os pedidos de Permitir / Negar; sempre presente', services: 'Sites vigiados, containers e CI, em bolinhas', sessions: 'O que está trabalhando, o que terminou e o que espera você',
  limits: 'Janelas de 5 horas e semanal, com a projeção', computers: 'CPU, memória, discos e rede de cada computador',
  'gh-reviews': 'PRs esperando a sua revisão, com aviso quando chega um', 'gh-prs': 'Seus PRs abertos, com o CI e as revisões',
  'gh-issues': 'Issues atribuídas a você', 'gh-notifs': 'Notificações não lidas do GitHub', value: 'Um número ou texto que você manda com mirante push NOME VALOR',
  status: 'Se Anthropic, OpenAI, GitHub e outros estão no ar, pelas páginas de status deles', pomodoro: 'Foco e pausa com aviso sonoro; o tempo fica no tablet',
  notes: 'Uma lista de coisas para fazer, guardada no servidor', music: 'O que toca no Spotify ou no Música do Mac, com os controles', zones: 'A hora em outras cidades' };
const SIZE_NAME = { s: 'P', m: 'M', l: 'G' };
const wdef = (t, size) => ({ id: 'w-' + t, type: t, size });
const DEFAULT_LAYOUT = { version: 1, pages: [
  { id: 'painel', name: 'Painel', kind: 'cols', cols: [
    { w: .92, items: [wdef('clock', 'm'), wdef('meeting', 'm'), wdef('agenda', 'l')] },
    { w: 1.12, items: [wdef('approvals', 'm'), wdef('services', 'm'), wdef('sessions', 'l')] },
    { w: 1, items: [wdef('limits', 'm'), wdef('computers', 'l')] }] },
  { id: 'deck', name: 'Deck', kind: 'deck' }, { id: 'tarefas', name: 'Tarefas', kind: 'tarefas' }] };
const LAYOUT_SLOT = 'mirante.layout.v1', MAX_PAGES = 30, DOTS_MAX = 9;
const clone = o => JSON.parse(JSON.stringify(o));
let LAYOUT = (() => { try { const l = JSON.parse(localStorage.getItem(LAYOUT_SLOT) || 'null'); if (l && l.pages && l.pages.length) return l; } catch (e) {} return clone(DEFAULT_LAYOUT); })();
let layoutKey = '', EDIT = null, PAGE_IDS = [];
const pagesEl = $('pages');
const pageIdx = () => Math.round(pagesEl.scrollLeft / Math.max(1, pagesEl.clientWidth));

function widgetHTML(w) {
  const W = WIDGETS[w.type]; if (!W) return '';
  const tag = w.cfg && (w.cfg.label || w.cfg.title || w.cfg.key), nm = W.multi && tag ? (w.type === 'value' ? 'Valor' : W.name) + ' · ' + tag : W.name;
  const edit = EDIT ? `<div class="wedit"><b>${esc(nm)}</b><button data-we="up" data-w="${esc(w.id)}" aria-label="Subir">↑</button><button data-we="down" data-w="${esc(w.id)}" aria-label="Descer">↓</button><button data-we="left" data-w="${esc(w.id)}" aria-label="Coluna da esquerda">←</button><button data-we="right" data-w="${esc(w.id)}" aria-label="Coluna da direita">→</button>${W.sizes.length > 1 ? `<button data-we="size" data-w="${esc(w.id)}" aria-label="Tamanho">${SIZE_NAME[w.size] || 'M'}</button>` : ''}${W.fields ? `<button data-we="cfg" data-w="${esc(w.id)}" aria-label="Ajustes do widget">⋯</button>` : ''}${W.fixed ? '' : `<button class="rm" data-we="rm" data-w="${esc(w.id)}" aria-label="Remover">×</button>`}</div>` : '';
  return `<div class="wg w-${esc(w.size || W.def)}" data-wid="${esc(w.id)}" data-type="${esc(w.type)}">${edit}${W.html(w)}</div>`;
}
function pageHTML(p, pi) {
  const id = esc(p.id);
  if (p.kind === 'deck') return `<section class="page deck" id="pg-${id}" data-pid="${id}"><div class="dhead"><h2>${esc(p.name || 'Deck')}</h2><div class="seg" id="tabs" role="tablist"></div><div class="mbar" id="dmeet"></div><p id="dhint">Toque para executar · segure para ver detalhes</p></div><div class="dgrid" id="dgrid"></div></section>`;
  if (p.kind === 'tarefas') return `<section class="page tq" id="pg-${id}" data-pid="${id}"><div class="dhead"><h2 id="ttitle">Tarefas</h2><div class="seg" id="tviews" role="tablist"></div><p id="tsum"></p></div><div class="seg chips" id="tfilters"></div><div class="cols" id="tcols"></div></section>`;
  const cols = (p.cols || []).map(c => `minmax(0,${+c.w || 1}fr)`).join(' ');
  return `<section class="page cpage" id="pg-${id}" data-pid="${id}" style="--cols:${cols}">${(p.cols || []).map((c, ci) => `<section class="col" data-ci="${ci}">` +
    `<div class="cedit"><button data-wc="-" data-pc="${pi}:${ci}" aria-label="Coluna mais estreita">−</button>largura<button data-wc="+" data-pc="${pi}:${ci}" aria-label="Coluna mais larga">+</button></div>` +
    c.items.map(widgetHTML).join('') + `<button class="wadd" data-wadd="${pi}:${ci}">+ Widget</button></section>`).join('')}</section>`;
}
// buildPages draws the pages from the layout (or from the copy being edited) and fills them with the current data
function buildPages() {
  const L = EDIT || LAYOUT, keep = PAGE_IDS[pageIdx()];
  pagesEl.innerHTML = L.pages.map(pageHTML).join('');
  PAGE_IDS = L.pages.map(p => p.id);
  $('dots').classList.toggle('many', L.pages.length > DOTS_MAX);
  $('dots').innerHTML = L.pages.length > DOTS_MAX
    ? `<button data-pgstep="-1" aria-label="Página anterior">‹</button><button class="pgname" data-pglist aria-label="Escolher a página"><b></b><small></small></button><button data-pgstep="1" aria-label="Próxima página">›</button>`
    : L.pages.map((p, i) => `<button data-go="${i}" aria-label="${esc(p.name)}"><i></i></button>`).join('');
  const first = pagesEl.querySelector('.cpage');
  if (first) first.lastElementChild.insertAdjacentHTML('beforeend', `<div class="sample" id="sample"${DEMO ? '' : ' hidden'}>Dados de exemplo · toque em qualquer card para ver detalhes</div>`);
  if (!DEMO && ERRS.length) { $('sample').textContent = ERRS.join(' · '); $('sample').hidden = false; }
  document.body.classList.toggle('editing', !!EDIT); $('ebar').hidden = !EDIT;
  render(); clock(); renderDeck(); deckMeet(); renderTrello(); icons();
  const k = Math.max(0, PAGE_IDS.indexOf(keep)); goPage(k, false); syncDots();
}
function pgListSheet() {
  const L = EDIT || LAYOUT, cur = pageIdx(), kind = { cols: 'colunas', deck: 'deck de atalhos', tarefas: 'tarefas' };
  return { html: `<div class="who">${L.pages.length} páginas</div><h3>Ir para a página</h3><div class="pglist">${L.pages.map((p, i) => `<button data-go="${i}" class="${i === cur ? 'act' : ''}"><span class="num">${i + 1}</span><b>${esc(p.name || 'Página')}</b><small>${p.kind === 'cols' ? ((n) => n === 1 ? '1 widget' : n + ' widgets')((p.cols || []).reduce((n, c) => n + c.items.length, 0)) : kind[p.kind]}</small></button>`).join('')}</div>` };
}
function goPage(i, smooth = true) { pagesEl.scrollTo({ left: i * pagesEl.clientWidth, behavior: smooth ? 'smooth' : 'auto' }); }
function syncDots() { const i = pageIdx(), L = EDIT || LAYOUT;
  if (L.pages.length > DOTS_MAX) { const n = $('dots').querySelector('.pgname'); if (n) { n.querySelector('b').textContent = (L.pages[i] || {}).name || ''; n.querySelector('small').textContent = `${i + 1} de ${L.pages.length}`; } }
  else document.querySelectorAll('#dots button').forEach((b, k) => b.classList.toggle('act', k === i));
  const h = i ? '#' + PAGE_IDS[i] : ''; if (!EDIT && location.hash !== h) try { history.replaceState(null, '', h || location.pathname + location.search); } catch (e) {} }
pagesEl.addEventListener('scroll', () => { clearTimeout(pagesEl._t); pagesEl._t = setTimeout(syncDots, 80); });
window.addEventListener('hashchange', () => goPage(Math.max(0, PAGE_IDS.indexOf(location.hash.slice(1)))));
function useLayout(l) {                                       // a layout from the server
  const k = JSON.stringify(l); if (k === layoutKey) return;
  layoutKey = k; LAYOUT = l; try { localStorage.setItem(LAYOUT_SLOT, k); } catch (e) {}
  if (!EDIT) buildPages();
}

/* ---------- editing the layout on the tablet ---------- */
function enterEdit() { if (EDIT) return; closeSheet(); EDIT = clone(LAYOUT); buildPages(); toast('Editando: use as setas, o tamanho e o ×; depois toque em Salvar'); }
function leaveEdit() { EDIT = null; buildPages(); }
function findW(id) {
  for (let pi = 0; pi < EDIT.pages.length; pi++) { const p = EDIT.pages[pi]; if (!p.cols) continue;
    for (let ci = 0; ci < p.cols.length; ci++) { const wi = p.cols[ci].items.findIndex(x => x.id === id); if (wi >= 0) return { p, pi, ci, wi, col: p.cols[ci] }; } }
  return null;
}
const placed = t => EDIT.pages.some(p => (p.cols || []).some(c => c.items.some(w => w.type === t)));
function editWidget(op, id) {
  const f = findW(id); if (!f) return;
  const it = f.col.items[f.wi], W = WIDGETS[it.type];
  if (op === 'up' && f.wi > 0) f.col.items.splice(f.wi - 1, 0, f.col.items.splice(f.wi, 1)[0]);
  if (op === 'down' && f.wi < f.col.items.length - 1) f.col.items.splice(f.wi + 1, 0, f.col.items.splice(f.wi, 1)[0]);
  if (op === 'left' || op === 'right') {
    const to = f.p.cols[f.ci + (op === 'left' ? -1 : 1)];
    if (!to) return toast(op === 'left' ? 'Já está na primeira coluna' : 'Já está na última coluna');
    if (to.items.length >= 8) return toast('Essa coluna já tem 8 widgets');
    f.col.items.splice(f.wi, 1); to.items.splice(Math.min(f.wi, to.items.length), 0, it);
  }
  if (op === 'size') { const i = W.sizes.indexOf(it.size); it.size = W.sizes[(i + 1) % W.sizes.length]; }
  if (op === 'cfg') return openSheet('wcfg', id);
  if (op === 'rm') { if (W.fixed) return toast('As autorizações ficam sempre na tela: é por elas que você responde aos pedidos'); f.col.items.splice(f.wi, 1); }
  buildPages();
}
function editColumn(op, pc) {
  const [pi, ci] = pc.split(':').map(Number), c = EDIT.pages[pi] && EDIT.pages[pi].cols[ci]; if (!c) return;
  c.w = Math.round(Math.min(1.6, Math.max(.6, (+c.w || 1) + (op === '+' ? .15 : -.15))) * 20) / 20; buildPages();
}
function curPage() { return EDIT.pages[Math.min(pageIdx(), EDIT.pages.length - 1)]; }
function newPageId() { let n = EDIT.pages.length + 1; while (EDIT.pages.some(p => p.id === 'p' + n)) n++; return 'p' + n; }
function editPage(op, arg) {
  const pi = EDIT.pages.indexOf(curPage()), p = EDIT.pages[pi];
  const hasFixed = q => (q.cols || []).some(c => c.items.some(w => WIDGETS[w.type] && WIDGETS[w.type].fixed));
  if (op === 'name') { p.name = String(arg).trim().slice(0, 24) || p.name; buildPages(); return; }
  if (op === 'addcol') { if (p.cols.length >= 4) return toast('No máximo 4 colunas'); p.cols.push({ w: 1, items: [] }); }
  if (op === 'rmcol') {
    if (p.cols.length <= 1) return toast('A página precisa de pelo menos 1 coluna');
    const last = p.cols[p.cols.length - 1], prev = p.cols[p.cols.length - 2];
    if (prev.items.length + last.items.length > 8) return toast('A coluna ao lado ficaria com mais de 8 widgets: tire alguns antes');
    prev.items.push(...last.items); p.cols.pop();
  }
  if (op === 'left' && pi > 0) { EDIT.pages.splice(pi - 1, 0, EDIT.pages.splice(pi, 1)[0]); buildPages(); goPage(pi - 1, false); syncDots(); sheet(); return; }
  if (op === 'right' && pi < EDIT.pages.length - 1) { EDIT.pages.splice(pi + 1, 0, EDIT.pages.splice(pi, 1)[0]); buildPages(); goPage(pi + 1, false); syncDots(); sheet(); return; }
  if (op === 'rm') {
    if (EDIT.pages.length <= 1) return toast('O painel precisa de pelo menos uma página');
    if (hasFixed(p)) return toast('Esta página tem as autorizações: mova-as para outra página antes');
    EDIT.pages.splice(pi, 1); closeSheet(); buildPages(); return;
  }
  if (op === 'add') {
    if (EDIT.pages.length >= MAX_PAGES) return toast(`No máximo ${MAX_PAGES} páginas`);
    const np = arg === 'cols' ? { id: newPageId(), name: 'Página ' + (EDIT.pages.length + 1), kind: 'cols', cols: [{ w: 1, items: [] }, { w: 1, items: [] }] }
      : { id: arg === 'deck' ? 'deck' : 'tarefas', name: arg === 'deck' ? 'Deck' : 'Tarefas', kind: arg };
    if (EDIT.pages.some(q => q.id === np.id)) np.id = newPageId();
    EDIT.pages.splice(pi + 1, 0, np); closeSheet(); buildPages(); goPage(pi + 1, false); syncDots(); return;
  }
  buildPages(); sheet();
}
function lpageSheet() {
  if (!EDIT) return null;
  const p = curPage(), kinds = EDIT.pages.map(q => q.kind);
  return { html: `<div class="who">Editando a tela</div><h3>Página ${EDIT.pages.indexOf(p) + 1} de ${EDIT.pages.length}</h3>
    <div class="lrow"><input id="lp-name" maxlength="24" value="${esc(p.name || '')}" aria-label="Nome da página"><button class="btn ghost" data-lp="left">← Mover</button><button class="btn ghost" data-lp="right">Mover →</button></div>
    ${p.kind === 'cols' ? `<div class="lrow"><span style="margin-right:auto">${p.cols.length} coluna${p.cols.length > 1 ? 's' : ''}</span><button class="btn ghost" data-lp="rmcol">− Coluna</button><button class="btn ghost" data-lp="addcol">+ Coluna</button></div>` : `<p class="lead">${p.kind === 'deck' ? 'O deck de atalhos' : 'O quadro de tarefas do Trello'} ocupa a página inteira.</p>`}
    <div class="lrow"><button class="btn ghost" data-lp="rm" style="color:var(--red)">Remover esta página</button></div>
    <h5>ADICIONAR PÁGINA DEPOIS DESTA</h5><div class="lopts">
      <button data-lp="add" data-k="cols"><b>Colunas de widgets</b><small>Uma página nova com 2 colunas vazias</small></button>
      <button data-lp="add" data-k="deck"${kinds.includes('deck') ? ' disabled' : ''}><b>Deck de atalhos</b><small>${kinds.includes('deck') ? 'Já existe' : 'Os botões que abrem apps e sites no computador'}</small></button>
      <button data-lp="add" data-k="tarefas"${kinds.includes('tarefas') ? ' disabled' : ''}><b>Tarefas</b><small>${kinds.includes('tarefas') ? 'Já existe' : 'O quadro do Trello'}</small></button></div>`,
    after: () => { $('lp-name').onchange = e => editPage('name', e.target.value); } };
}
function waddSheet(pc) {
  if (!EDIT) return null;
  const off = t => !WIDGETS[t].multi && placed(t);
  const opts = Object.entries(WIDGETS).map(([t, W]) => `<button data-addw="${t}" data-pc="${esc(pc)}"${off(t) ? ' disabled' : ''}><b>${esc(W.name)}</b><small>${off(t) ? 'Já está na tela' : esc(WDESC[t] || '')}</small></button>`).join('');
  return { html: `<div class="who">Editando a tela</div><h3>Adicionar widget</h3><p class="lead">Valor, Notas e Relógios do mundo podem aparecer várias vezes; os outros, uma vez cada.</p><div class="lopts">${opts}</div>` };
}
function wcfgSheet(id) {
  if (!EDIT) return null;
  const f = findW(id); if (!f) return null;
  const it = f.col.items[f.wi], W = WIDGETS[it.type], c = it.cfg || {};
  return { html: `<div class="who">Editando a tela</div><h3>${esc(W.name)}</h3><p class="lead">${esc(WDESC[it.type] || '')}</p>
    ${W.fields.map(x => `<label class="fl">${esc(x.label)}<input id="wf-${x.key}" maxlength="200" value="${esc(c[x.key] || '')}" placeholder="${esc(x.ph || '')}" autocapitalize="off" autocorrect="off" spellcheck="false"></label>`).join('')}
    ${it.type === 'value' ? '<p class="note">No computador: <code>mirante push NOME 42</code>. Números ganham um gráfico pequeno; textos aparecem como estão.</p>' : ''}
    ${it.type === 'sessions' ? '<p class="note">Separe com vírgula. <code>api-*</code> pega todos que começam com api-; <code>!teste-*</code> tira. Provedores: claude, codex, gemini, copilot, cursor. Vazio mostra tudo.</p>' : ''}
    ${it.type === 'zones' ? '<p class="note">O fuso é o nome IANA, como <code>Europe/Lisbon</code>, <code>America/New_York</code> ou <code>Asia/Tokyo</code>.</p>' : ''}
    ${it.type === 'status' ? '<p class="note">Disponíveis: anthropic, openai, github, cloudflare, vercel, supabase, npm.</p>' : ''}
    ${it.type.startsWith('gh-') ? '<p class="note">Vazio mostra todos os repositórios. Separe com vírgula; <code>dono/*</code> pega todos de um dono.</p>' : ''}
    <div class="lrow"><button class="btn allow" data-wcfgok="${esc(id)}">Aplicar</button></div>` };
}
let TPLS = null;
function tplSheet() {
  if (!EDIT) return null;
  if (!TPLS) { TPLS = [{ id: 'padrao', name: 'Padrão', desc: 'Tudo numa página: agenda, sessões, limites e computadores; depois o deck e as tarefas.', layout: DEFAULT_LAYOUT }];
    if (!DEMO) api('GET', 'api/layout').then(d => { TPLS = d.templates || TPLS; sheet(); }).catch(() => {}); }
  return { html: `<div class="who">Editando a tela</div><h3>Modelos prontos</h3><p class="lead">O modelo substitui a arrumação que está sendo editada. Nada é salvo até você tocar em Salvar.</p>
    <div class="lopts">${TPLS.map((t, i) => `<button data-tpl="${i}"><b>${esc(t.name)}</b><small>${esc(t.desc || '')}</small></button>`).join('')}</div>` };
}
function saveEdit() {
  const l = EDIT;
  if (DEMO) { LAYOUT = l; EDIT = null; buildPages(); toast('Tela salva (demonstração: só neste navegador)'); return; }
  api('PUT', 'api/layout', l).then(saved => { EDIT = null; layoutKey = ''; useLayout(saved); if (!EDIT) buildPages(); toast('Tela salva'); }).catch(e => toast(e.message));
}
document.addEventListener('click', e => {
  const t = e.target.closest('[data-we],[data-wc],[data-wadd],[data-eb],[data-lp],[data-addw],[data-tpl],[data-editlayout],[data-wcfgok]'); if (!t) return;
  e.stopPropagation(); e.preventDefault();
  const d = t.dataset;
  if (d.editlayout !== undefined) return enterEdit();
  if (!EDIT) return;
  if (d.we) return editWidget(d.we, d.w);
  if (d.wc) return editColumn(d.wc, d.pc);
  if (d.wadd) return openSheet('wadd', d.wadd);
  if (d.addw) {
    const [pi, ci] = d.pc.split(':').map(Number), c = EDIT.pages[pi].cols[ci];
    if (c.items.length >= 8) return toast('Essa coluna já tem 8 widgets');
    let id = 'w-' + d.addw, n = 2; while (findW(id)) id = 'w-' + d.addw + '-' + n++;
    c.items.push({ id, type: d.addw, size: WIDGETS[d.addw].def }); closeSheet(); buildPages();
    if ((WIDGETS[d.addw].fields || []).some(x => x.req)) openSheet('wcfg', id);
    return;
  }
  if (d.wcfgok) {
    const f = findW(d.wcfgok); if (!f) return closeSheet();
    const it = f.col.items[f.wi], cfg = {};
    for (const x of WIDGETS[it.type].fields) { const v = $('wf-' + x.key).value.trim(); if (v) cfg[x.key] = v; else if (x.req) return toast('Preencha: ' + x.label.toLowerCase()); }
    if (cfg.key) cfg.key = cfg.key.toLowerCase();
    if (cfg.key && !/^[a-z0-9][a-z0-9_.-]{0,39}$/.test(cfg.key)) return toast('Nome do valor: letras minúsculas, números, ponto, hífen ou sublinhado');
    if (cfg.zones) { const bad = parseZones(cfg.zones).filter(z => !z.ok).map(z => z.tz); if (bad.length) return toast('Fuso desconhecido: ' + bad.join(', ')); }
    for (const k of ['focus', 'pause']) if (cfg[k] && !(+cfg[k] >= 1 && +cfg[k] <= 180)) return toast('Minutos: de 1 a 180');
    if (Object.keys(cfg).length) it.cfg = cfg; else delete it.cfg;
    closeSheet(); buildPages(); return;
  }
  if (d.lp) return editPage(d.lp, d.k);
  if (d.tpl) { const tp = TPLS[+d.tpl]; if (tp) { EDIT = clone(tp.layout); closeSheet(); buildPages(); goPage(0, false); syncDots(); toast(`Modelo ${tp.name}: toque em Salvar para usar`); } return; }
  if (d.eb === 'page') return openSheet('lpage');
  if (d.eb === 'tpl') return openSheet('tpl');
  if (d.eb === 'cancel') return leaveEdit();
  if (d.eb === 'save') return saveEdit();
}, true);
// a long press on a widget or on the empty background of a page starts editing, like the iPad home screen
let lw = null, lwX = 0, lwY = 0, lwFired = false;
const editSpot = t => t.closest('.cpage .wg') || (t.matches('.page, .page > div, .cpage .col, .dgrid') && !t.closest('.tile, #dots'));
document.addEventListener('pointerdown', e => { if (EDIT || cur) return; if (!editSpot(e.target)) return; lwX = e.clientX; lwY = e.clientY;
  lw = setTimeout(() => { lw = null; lwFired = true; if (navigator.vibrate) navigator.vibrate(15); enterEdit(); }, 700); });
document.addEventListener('pointermove', e => { if (lw && Math.hypot(e.clientX - lwX, e.clientY - lwY) > 10) { clearTimeout(lw); lw = null; } });
['pointerup', 'pointercancel'].forEach(n => document.addEventListener(n, () => { clearTimeout(lw); lw = null; }));
document.addEventListener('click', e => { if (lwFired) { lwFired = false; e.stopPropagation(); e.preventDefault(); } }, true);
document.addEventListener('contextmenu', e => { if (editSpot(e.target)) e.preventDefault(); });

/* ---------- events ---------- */
document.addEventListener('click', e => {
  const t = e.target.closest('[data-alw],[data-pmset],[data-pmv],[data-dyweek],[data-favt],[data-pgstep],[data-pglist],[data-stx],[data-pm],[data-nt],[data-ntclr],[data-mu],[data-gh],[data-ghopen],[data-focus],[data-set],[data-sv],#svc,[data-svopen],[data-test],[data-nightnow],#wx,[data-info],[data-dec],[data-close],[data-ss],[data-ap],[data-lim],[data-pc],[data-ev],[data-tile],[data-tab],[data-add],[data-del],[data-fire],[data-go],[data-meet],[data-tc],[data-mv],[data-tv],[data-tf],[data-otr],#agHead,#approval.ap');
  if (!t) { if (e.target.id === 'modal') closeSheet(); return; }
  if (t.dataset.alw) { e.stopPropagation(); const i = +(t.dataset.i || 0); if (t.dataset.alw === 'pick') return openSheet('approval', i); return decide(true, i, +t.dataset.alw); }
  if (t.dataset.dec !== undefined) { e.stopPropagation(); decide(t.dataset.dec === '1', +(t.dataset.i || 0)); return; }
  if (t.dataset.close !== undefined) return closeSheet();
  if (t.dataset.focus) { e.stopPropagation(); closeSheet(); return focus(t.dataset.focus); }
  if (t.dataset.set !== undefined) return openSheet('set');
  if (t.dataset.sv) return openSheet('svc', t.dataset.sv);
  if (t.dataset.gh) return openSheet('gh', t.dataset.gh);
  if (t.dataset.stx) return openSheet('stx', t.dataset.stx);
  if (t.dataset.pm) return pomoAct(t.dataset.pm);
  if (t.dataset.nt) { const [id, i] = t.dataset.nt.split('|'), items = ((NOTES[id] || {}).items || []).map(x => Object.assign({}, x)); if (items[+i]) { items[+i].done = !items[+i].done; saveNote(id, items); } return; }
  if (t.dataset.ntclr !== undefined) { const id = t.closest('.wg').dataset.wid; saveNote(id, ((NOTES[id] || {}).items || []).filter(x => !x.done)); return; }
  if (t.dataset.mu) {
    if (!MUSIC) return;
    if (t.dataset.mu === 'playpause') { MUSIC.pos = mpos(); MUSIC.at = Date.now(); MUSIC.state = MUSIC.state === 'playing' ? 'paused' : 'playing'; music(); }
    return DEMO ? toast(t.dataset.mu === 'playpause' ? 'Tocar / pausar' : t.dataset.mu === 'next' ? 'Próxima faixa' : 'Faixa anterior') : send('POST', 'api/music/' + t.dataset.mu, {}, '');
  }
  if (t.dataset.ghopen) return DEMO ? toast('Abrindo no Chrome do Mac mini') : send('POST', 'api/github/open', { url: t.dataset.ghopen }, 'Abrindo no computador');
  if (t.dataset.svopen) return DEMO ? toast('Abrindo a execução do CI no Mac mini') : send('POST', 'api/services/open', { key: t.dataset.svopen }, 'Abrindo no computador');
  if (t.dataset.test !== undefined) {
    flash();
    const u = unlockAudio();
    if (!u) return toast('Este navegador não toca som.');
    u.then(() => {
      if (actx.state === 'running') { tones('ap'); toast('Tocando. Sem som? Suba o volume do tablet (botões laterais).'); }
      else toast('O tablet não liberou o som (' + actx.state + '). Toque de novo em Testar som.');
    });
    return;
  }
  if (t.dataset.nightnow !== undefined) { closeSheet(); nightForce = true; return setNight(true); }
  if (t.id === 'wx') return openSheet('wx');
  if (t.id === 'svc') return openSheet('svall');
  if (t.dataset.tile) { if (lpDone) { lpDone = false; return; } return fire(t.dataset.tile); }
  if (t.dataset.tab) { tab = t.dataset.tab; return renderDeck(); }
  if (t.dataset.add !== undefined) return openSheet('add');
  if (t.dataset.fire) { closeSheet(); return fire(t.dataset.fire); }
  if (t.dataset.favt) return toggleFav(t.dataset.favt);
  if (t.dataset.pmset !== undefined) return openSheet('pmset');
  if (t.dataset.pmv) { const [k, v] = t.dataset.pmv.split(':'); return pomoSet(k, +v); }
  if (t.dataset.dyweek !== undefined) return openSheet('week');
  if (t.dataset.del && !DEMO) { const b = CUSTOM.find(x => x.id === t.dataset.del); closeSheet(); if (b) send('DELETE', 'api/custom/' + encodeURIComponent(b.bid), null, 'Botão removido'); return; }
  if (t.dataset.del) { CUSTOM = CUSTOM.filter(x => x.id !== t.dataset.del); saveCustom(); closeSheet(); renderDeck(); return toast('Botão removido'); }
  if (t.dataset.go) { closeSheet(); return goPage(+t.dataset.go); }
  if (t.dataset.pgstep) return goPage(Math.max(0, Math.min(PAGE_IDS.length - 1, pageIdx() + +t.dataset.pgstep)));
  if (t.dataset.pglist !== undefined) return openSheet('pglist');
  if (t.dataset.meet) return meetAct(t.dataset.meet, t.dataset.e);
  if (t.dataset.tc) return openSheet('tcard', t.dataset.tc);
  if (t.dataset.mv) { const c = TCARDS.find(x => x.id === t.dataset.id); if (c) { if (!DEMO) send('POST', `api/cards/${encodeURIComponent(c.id)}/move`, { list: t.dataset.mv }, ''); c.list = t.dataset.mv; toast(`Cartão movido para ${c.list}`); renderTrello(); sheet(); } return; }
  if (t.dataset.tv) { tview = t.dataset.tv; return renderTrello(); }
  if (t.dataset.tf !== undefined) { tfilter = t.dataset.tf; return renderTrello(); }
  if (t.dataset.otr) return DEMO ? toast('Abrindo o cartão no Chrome do Mac mini') : send('POST', `api/cards/${encodeURIComponent(t.dataset.otr)}/open`, {}, 'Abrindo o cartão no computador');
  if (t.dataset.ss) return openSheet('session', t.dataset.ss);
  if (t.dataset.ap) return openSheet('approval', +t.dataset.ap);
  if (t.dataset.info) return openSheet('info');
  if (t.dataset.lim) return openSheet('limit', t.dataset.lim);
  if (t.dataset.pc) return openSheet('pc', +t.dataset.pc);
  if (t.dataset.ev) return openSheet('event', t.dataset.ev);
  if (t.id === 'agHead') return openSheet('week');
  if (t.id === 'approval') return openSheet('approval', 0);
});
document.addEventListener('keydown', e => {
  if (e.key === 'Escape') closeSheet();
  if (!cur && !e.target.matches('input,select') && (e.key === 'ArrowRight' || e.key === 'ArrowLeft')) goPage(Math.max(0, Math.min(PAGE_IDS.length - 1, pageIdx() + (e.key === 'ArrowRight' ? 1 : -1))));
  if ((e.key === 'Enter' || e.key === ' ') && e.target.matches('[role=button]')) { e.preventDefault(); e.target.click(); }
});
let tt;
function toast(msg) { const t = $('toast'); t.textContent = msg; t.classList.add('show'); clearTimeout(tt); tt = setTimeout(() => t.classList.remove('show'), 2600); }
function render() { status(); agenda(); days(); approval(); services(); sessions(); limits(); pcs(); weather(); github(); values(); extStatus(); notes(); music(); batteries(); zones(); pomo(); if (!cur || cur.kind !== 'add') sheet(); }

/* ---------- server connection ---------- */
async function api(method, path, body) {
  const r = await fetch(path, { method, credentials: 'same-origin', headers: { 'Content-Type': 'application/json', 'X-Mirante': '1' },
    body: body === null || body === undefined ? undefined : JSON.stringify(body) });
  let d = {}; try { d = await r.json(); } catch (e) {}
  if (!r.ok) throw new Error(d.error || ('Erro ' + r.status));
  return d;
}
function send(method, path, body, okMsg) { return api(method, path, body).then(() => { if (okMsg) toast(okMsg); }).catch(e => toast(e.message)); }

const GB = b => (b || 0) / 1073741824;
const fmtB = b => b >= 1073741824 ? br(GB(b).toFixed(1)) + ' GB' : Math.round((b || 0) / 1048576) + ' MB';
const fmtTok = n => !n ? '' : n >= 1e6 ? br((n / 1e6).toFixed(1)) + 'M' : Math.round(n / 1000) + 'k';
const MEMC = { Apps: '#a78bfa', Usada: '#a78bfa', Wired: '#f472b6', Compartilhada: '#f472b6', Comprimida: '#fb923c', Cache: '#60a5fa', Livre: 'rgba(255,255,255,.12)' };
const two = a => a && a.length > 1 ? a : [a && a.length ? a[0] : 0, a && a.length ? a[0] : 0];
let deckKey = '', boardKey = '', errKey = '';

// A new server can carry a new page: reload once nothing is open, so the tablet never keeps running old code.
let APP_BUILD = null, RELOAD_DUE = false;
function checkBuild(b) {
  if (!b) return;
  if (APP_BUILD === null) APP_BUILD = b; else if (b !== APP_BUILD) RELOAD_DUE = true;
  reloadIfIdle();
}
function reloadIfIdle() { if (RELOAD_DUE && !EDIT && !cur && !document.querySelector('input:focus,textarea:focus')) location.reload(); }
setInterval(reloadIfIdle, 30000);
function apply(s) {
  checkBuild(s.app);
  if (s.layout && s.layout.pages) useLayout(s.layout);
  const now = Date.now(), skew = now - s.now, T = t => t + skew;
  ACC = s.calendars.map(c => ({ id: c.name, c: c.color }));
  EVENTS = s.events.map(e => ({ id: e.id, s: new Date(T(e.start)), e: new Date(T(e.end)), n: e.title || '(sem título)', acc: e.cal, where: e.where || '', link: e.link || '', people: e.people || [], desc: e.desc || '' }));
  APPROVALS = s.approvals.map(a => ({ id: a.id, tool: a.tool, app: a.app, proj: a.project, pc: a.machine, kind: a.kind, cwd: a.cwd, cmd: a.cmd, input: a.input,
    said: a.said || '—', session: a.session, always: a.always || [], exp: T(a.expiresAt), left: Math.max(0, Math.round((T(a.expiresAt) - now) / 1000)) }));
  SESSIONS = s.sessions.map(x => ({ id: x.id, tool: x.tool, proj: x.project, title: x.title || '', pc: x.machine, st: x.status, since: Math.max(0, now - T(x.lastAt)),
    start: x.startedAt ? Math.max(0, now - T(x.startedAt)) : 0, model: x.model || '—', tok: fmtTok(x.tokens), ctx: [Math.round((x.ctxUsed || 0) / 1000), Math.round((x.ctxMax || 0) / 1000)],
    branch: x.branch || '—', cwd: x.cwd, msg: x.lastMsg || '', where: x.where || '', question: x.question || '', options: x.options || [], tools: (x.tools || []).map(u => [Math.max(0, Math.round((now - T(u.at)) / MIN)), u.name, u.detail || '']) }));
  LIMITS = s.limits.map(L => {
    const win = L.windowSec * 1000, end = T(L.resetsAt), start = end - win, reset = Math.max(0, end - now);
    const x = { who: L.tool, k: L.label, used: Math.round(L.used), win, reset, plan: L.plan || '', at: T(L.at) };
    x.hist = [[0, 0]].concat((L.hist || []).map(p => [Math.min(1, Math.max(0, (T(p.t) - start) / win)), p.u])).concat([[elapsed(x), L.used]]);
    return x;
  });
  PCS = s.machines.map(m => {
    const load = br(((m.load || [0])[0] || 0).toFixed(2));
    return { nm: m.name, online: m.online, seen: m.seenAt ? T(m.seenAt) : 0, up: m.bootAt ? dur(now - m.bootAt) : '—',
      chip: m.os === 'darwin' ? (m.chip || 'Mac') : 'load ' + load, cores: [m.cores, m.os === 'darwin' ? '' : m.chip].filter(Boolean).join(' · '),
      temp: m.temp ? Math.round(m.temp) + ' °C' : '—', load, ram: [+GB(m.memUsed).toFixed(1), Math.round(GB(m.memTotal))], swap: +GB(m.swapUsed).toFixed(1),
      press: m.pressure || '', mem: (m.memParts || []).map(p => [p.name, +GB(p.bytes).toFixed(1), MEMC[p.name] || '#94a3b8']),
      disks: (m.disks || []).map(d => [d.name, d.total ? Math.round(d.used / d.total * 100) : 0, Math.round(d.total / 1e9)]),
      procs: (m.procs || []).map(p => [p.name, p.cpu, fmtB(p.mem)]), hist: two(m.hist), down: two((m.rx || []).map(v => v / 1024)),
      upl: two((m.tx || []).map(v => v / 1024)), cpu: Math.round(m.cpu || 0) };
  });
  MACHS = s.machines.map(m => ({ id: m.machineId, name: m.name, os: m.os }));
  const main = (MACHS.find(m => m.os === 'darwin') || MACHS[0] || {}).id;
  const mt = s.meeting;
  MEET = mt ? { on: true, app: mt.app, title: mt.title, url: mt.url || '', ev: -1, since: T(mt.since), mic: mt.mic, cam: mt.cam, hand: mt.hand, sysIn: mt.sysIn, pc: mt.pc, leaveAt: MEET.leaveAt || 0 }
    : { on: false, leaveAt: 0 };
  const tiles = s.deck.map(b => ({ id: b.machine + ':' + b.id, bid: b.id, mid: b.machine, tab: b.tab || 'fav', l: b.label, i: b.icon || 'square', k: b.kind, t: b.detail,
    c: b.color || '#e8eaee', pc: b.pc, away: b.machine !== main, tog: b.toggle || '', custom: !!b.custom }));
  BUILTIN = tiles.filter(b => !b.custom); CUSTOM = tiles.filter(b => b.custom); FAVS = s.favs || [];
  if (s.apps && s.apps.length) APPS = s.apps;
  const b = s.board; TBOARD = !!b;
  if (b) {
    TCARDS = b.cards.map(c => ({ id: c.id, list: c.list, n: c.name, due: c.due ? new Date(c.due) : null, labels: c.labels || [], desc: c.desc || '', url: c.url }));
    LBL = {}; TCARDS.forEach(c => c.labels.forEach(([n, k]) => { LBL[n] = k; })); (b.filters || []).forEach(([n, k]) => { LBL[n] = k; });
    FILTERS = (b.filters || []).map(f => f[0]); MOVE_TO = b.moveTo || []; TCOLS = b.columns || []; TEXTRA = b.extra || []; TDONE = b.done || 'Feito';
    if (TEXTRA.length && !TEXTRA.includes(tcol4)) tcol4 = TEXTRA[0];
    $('ttitle').textContent = b.name || 'Tarefas';
  }
  WX = s.weather || null;
  GH = s.github ? Object.assign({}, s.github, { at: T(s.github.at) }) : null;
  VALS = {}; Object.entries(s.values || {}).forEach(([k, v]) => { VALS[k] = Object.assign({}, v, { at: T(v.at) }); });
  EXT = (s.status || []).map(x => Object.assign({}, x, { at: T(x.at), incidents: (x.incidents || []).map(i => Object.assign({}, i, { updated: T(i.updated) })), comps: x.comps || [] }));
  NOTES = s.notes || {};
  BATS = s.batteries || [];
  MUSIC = s.music ? Object.assign({}, s.music, { at: T(s.music.at) }) : null;
  SERVICES = (s.services || []).map(x => Object.assign({}, x, { at: T(x.at), since: x.since ? T(x.since) : 0 }));
  ERRS = s.errors || [];
  const net = ERRS.length && ERRS.every(e => /sem conexão/.test(e));
  $('sample').textContent = ERRS.length ? (net ? 'O servidor está sem internet (agendas, Trello e clima voltam sozinhos): ' : '') + ERRS.join(' · ') : '';
  $('sample').hidden = !ERRS.length;
  const ek = ERRS.join('|'); if (ek && ek !== errKey) toast(ERRS[0]); errKey = ek;
  render(); deckMeet(); notify();
  const dk = JSON.stringify([tiles, FAVS]); if (dk !== deckKey) { deckKey = dk; renderDeck(); }
  const bk = JSON.stringify(b); if (bk !== boardKey) { boardKey = bk; renderTrello(); if (cur && cur.kind === 'tcard') sheet(); }
}

function showPair() {
  $('pair').hidden = false;
  const send = () => api('POST', 'api/pair', { code: $('pair-code').value, name: $('pair-name').value }).then(() => location.reload()).catch(err => { $('pair-err').textContent = err.message; });
  $('pairf').onsubmit = e => { e.preventDefault(); $('pair-err').textContent = ''; send(); };
  if (ANDROID) $('pair-name').value = 'Tablet Android';
  if (PAIR_CODE) {
    $('pair-code').value = PAIR_CODE;
    // the iPad's Home Screen app keeps its own access, apart from Safari: there, keep the code for the app
    if (IOS && !STANDALONE) { $('pair-hint').hidden = false; $('pair-hint').innerHTML = `Primeiro instale o Mirante: toque em <b>Compartilhar</b> e em <b>Adicionar à Tela de Início</b>. Depois abra o Mirante pela Tela de Início e digite o código <b>${esc(PAIR_CODE)}</b> (vale 10 minutos). Para usar só no Safari, toque em Parear.`; }
    else send();
  }
  $('pair-code').focus();
}
const PAIR_CODE = (location.hash.match(/^#pair=([a-z0-9-]{4,12})$/i) || [])[1] || '';
if (PAIR_CODE) history.replaceState(null, '', location.pathname + location.search);

let es = null;
async function connect() {
  try {
    const r = await fetch('api/state', { credentials: 'same-origin' });
    if (r.status === 401) return showPair();
    if (r.ok) apply(await r.json());
  } catch (e) { OFFLINE = true; status(); setTimeout(connect, 5000); return; }
  es = new EventSource('api/stream');
  es.onopen = () => { if (OFFLINE) { OFFLINE = false; status(); } };
  es.onmessage = ev => {
    let d; try { d = JSON.parse(ev.data); } catch (e) { return; }
    if (d.notice !== undefined) { if (d.notice) toast(d.notice); return; }
    OFFLINE = false; apply(d);
  };
  es.onerror = () => { OFFLINE = true; status(); if (es.readyState === 2) { es = null; setTimeout(connect, 5000); } };
}

/* ---------- live behaviour ---------- */
if (!DEMO) {                                                  // start empty: the server fills everything
  EVENTS = []; APPROVALS = []; SESSIONS = []; LIMITS = []; PCS = []; ACC = []; BUILTIN = []; CUSTOM = []; TCARDS = []; FILTERS = []; LBL = {};
  MEET = { on: false, leaveAt: 0 }; $('sample').hidden = true; SERVICES = []; WX = null;
}
/* ---------- keep the screen on while the panel is visible (Screen Wake Lock; iOS 16.4+) ---------- */
let wake = null;
async function keepAwake() {
  if (!('wakeLock' in navigator) || document.visibilityState !== 'visible' || (wake && !wake.released)) return;
  try { wake = await navigator.wakeLock.request('screen'); } catch (e) { wake = null; }
}
document.addEventListener('visibilitychange', keepAwake);
document.addEventListener('pointerdown', keepAwake, { passive: true });   // some browsers only grant it after a tap
keepAwake();
buildPages();
{ const k = PAGE_IDS.indexOf(location.hash.slice(1)); if (k > 0) goPage(k, false); } syncDots();
setInterval(() => { clock(); remind(); nightTick(); pomoTick(); zones(); music(); }, 1000);
setInterval(() => {                                           // approval countdowns
  if (!APPROVALS.length) return;
  APPROVALS.forEach(a => { a.left = a.exp ? Math.max(0, Math.round((a.exp - Date.now()) / 1000)) : a.left - 1; });
  if (DEMO) {
    const gone = APPROVALS.filter(a => a.left <= 0);
    if (gone.length) { APPROVALS = APPROVALS.filter(a => a.left > 0); gone.forEach(a => toast(`Sem resposta · ${a.app} perguntou no terminal`));
      if (cur && cur.kind === 'approval' && !APPROVALS[cur.arg]) cur.arg = 0; render(); return; }
  }
  document.querySelectorAll('.cd').forEach(el => { const i = el.closest('.sheet') ? cur.arg : 0; if (APPROVALS[i]) el.textContent = countdown(APPROVALS[i]); });
}, 1000);
if (!DEMO) connect();
else {
setInterval(() => {                                           // metrics tick
  PCS.forEach(p => {
    const v = Math.max(3, Math.min(97, p.hist[59] + (Math.random() - .5) * 14)); p.hist.push(v); p.hist.shift(); p.cpu = Math.round(v);
    const d = Math.max(20, p.down[59] + (Math.random() - .5) * 500); p.down.push(d); p.down.shift(); p.upl.push(d * (.1 + Math.random() * .2)); p.upl.shift();
  });
  SESSIONS.forEach(s => s.since += 2000);
  pcs(); sessions(); agenda();
  if (cur && (cur.kind === 'pc' || cur.kind === 'session' || cur.kind === 'meet')) sheet();
}, 2000);
setTimeout(() => { APPROVALS.push(LATER); const s = SESSIONS.find(x => x.proj === LATER.proj); if (s) { s.st = 'wait'; s.since = 0; } render(); toast('Novo pedido · Codex em Mac mini'); }, 12000);
}
}
