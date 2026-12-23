# Instalação

O Mirante é um executável só (`mirante`), com quatro papéis:

| Papel | Onde roda | O que faz |
|---|---|---|
| `mirante server` | um computador sempre ligado | serve o painel ao tablet e junta os dados |
| `mirante agent` | cada computador | envia métricas, sessões, limites e reunião; executa os botões do deck |
| `mirante hook <ferramenta>` | cada computador | leva ao tablet os pedidos de autorização e as sessões das ferramentas de IA |
| `mirante setup` | cada computador | a página de configuração (só neste computador) |

## 1. Instalar

```sh
curl -fsSL https://raw.githubusercontent.com/ArturParanayba/mirante/main/install.sh | sh
```

O instalador baixa a versão pronta para o computador (Mac Apple Silicon ou Intel, Linux x86-64 ou ARM), confere a
soma SHA-256, instala em `~/.local/bin/mirante`, assina no Mac (veja [Permissões do Mac](#permissões-do-mac)) e
abre a página de configuração. Variáveis: `MIRANTE_VERSION=v0.2.0` (uma versão específica), `MIRANTE_DIR` (outra
pasta), `MIRANTE_NO_SETUP=1` (não abrir a página).

Enquanto o repositório for privado, o instalador baixa pelo `gh` (precisa de `gh auth login` com acesso ao
repositório). Para compilar você mesmo: `make build` (precisa do Go).

## 2. Página de configuração

`mirante setup` abre no navegador uma página servida só para este computador (`127.0.0.1`, porta aleatória, chave
de uso único no link). Ela fecha sozinha depois de 30 minutos sem uso. A primeira tela pergunta o caso:

- **Só tenho este computador:** servidor e coletor aqui, como serviços.
- **Este é o servidor:** um computador sempre ligado; os outros se ligam a ele com um convite.
- **Ligar a um servidor:** cole o código de convite gerado no servidor.

Num servidor sem tela (Linux por SSH), rode `mirante setup --no-open`, veja a porta no endereço que ele mostra e
abra um túnel com a mesma porta dos dois lados: `ssh -L 54321:127.0.0.1:54321 servidor`. Depois abra o endereço
completo (com a chave) no navegador do seu computador.

Telas do servidor: **Conexão**, **Tablets** (QR code de pareamento), **Tela do tablet** (páginas, colunas e
widgets; arraste para arrumar), **Computadores** (convites), **Agendas**,
**Trello** (chave, token e escolha do quadro e das colunas), **Clima**, **Sites vigiados** e **Serviço**. Telas de
cada computador: **Coletor** (servidor, Docker, GitHub Actions), **Botões do deck**, **Ferramentas de IA**,
**Permissões do Mac** e **Assinatura do Mac**. Cada mudança no servidor o reinicia sozinha.

## 3. Conexão

**Tailscale (recomendado).** Funciona de qualquer lugar, cifrado, sem abrir nada na internet. Instale o Tailscale no
servidor e no tablet, na mesma conta, e ligue **HTTPS Certificates** no painel do Tailscale (DNS). A página publica
o servidor com `tailscale serve` na porta 443 (ou 8443, se a 443 já é usada) e o endereço fica
`https://servidor.sua-rede.ts.net`.

**Pela internet, sem VPN.** Com o Tailscale em uso, a tela **Conexão** tem **Abrir para a internet**: o
[Funnel](https://tailscale.com/kb/1223/funnel) do Tailscale passa a atender o mesmo endereço de qualquer lugar, num
tablet sem o app do Tailscale (só nas portas 443, 8443 e 10000). Na primeira vez, o Tailscale pode pedir para liberar o
Funnel na sua conta, e a página mostra o link. O que protege o painel:

- quem não tem um tablet pareado só vê a tela de pareamento;
- um tablet só pareia pela internet com um código gerado para isso (tela **Tablets**, marque "vai parear pela
  internet"); os códigos valem 10 minutos, uma vez, com no máximo 5 tentativas por minuto;
- **Remover** na tela **Tablets** tira o acesso de um tablet em segundos;
- a opção "Pela internet, só ver o painel" deixa as autorizações, os botões e a arrumação da tela só para o Tailscale
  e a rede de casa.

**Só na rede de casa.** Sem VPN e sem cadastro, mas tablet e computadores precisam estar no mesmo Wi-Fi. O servidor
escuta num endereço da rede local (reserve esse endereço no roteador, para ele não mudar) e o tablet abre pelo nome
`computador.local` ou pelo IP.

- **Com HTTPS (recomendado):** o servidor cria uma autoridade de certificação própria. O tablet a instala uma vez (a
  tela Tablets mostra um QR code): no iPad, baixe o perfil, instale em Ajustes → Geral → VPN e Gerenciamento de
  Dispositivo e ligue a confiança em Ajustes → Geral → Sobre → Ajustes de Confiança de Certificados; no Android,
  instale o certificado em Configurações → Segurança → Criptografia e credenciais → Instalar certificado →
  Certificado CA. Os outros computadores aceitam o certificado só se ele bater com a impressão digital do convite.
  O certificado e o perfil são servidos sem HTTPS na porta seguinte (8788), para um tablet que ainda não confia.
- **Sem HTTPS:** funciona, mas o navegador não deixa o Mirante manter a tela acesa (desligue o bloqueio automático
  nos ajustes do tablet) e o tráfego só fica protegido pela senha do Wi-Fi.

## 4. Tablet

**iPad:** abra o endereço no Safari, toque em Compartilhar → Adicionar à Tela de Início e abra o Mirante por lá (a
Tela de Início guarda o acesso separado do Safari). **Android:** abra no Chrome e use o menu ⋮ → Instalar app.

Para parear, toque em **Parear tablet** na página de configuração e aponte a câmera do tablet para o QR code, ou
digite o código (vale 10 minutos, uma vez). No terminal do servidor: `mirante pair`.

**Arrumar a tela.** Na tela **Tela do tablet**, arraste os widgets entre as colunas, escolha o tamanho (pequeno,
médio ou grande), crie páginas e aplique um modelo pronto; depois de salvar, o tablet muda sozinho em alguns
segundos. No próprio tablet: segure o dedo num card ou num espaço vazio da página (ou Ajustes → Editar a tela) e use as
setas, o tamanho e o ×. No deck, segure um botão e toque em **Favoritar** para ele aparecer também na aba
Favoritos: é o mesmo botão, sem precisar criar outro.
Cabem até 30 páginas; com mais de 9, os pontinhos do rodapé viram o nome da página com setas, e um toque no
nome abre a lista de todas. O widget de autorizações fica sempre na tela. A arrumação fica em `~/.local/state/mirante/layout.json` no servidor.

Alguns widgets têm ajustes (o botão **⋯**): os do GitHub filtram por repositório (`dono/repo`, `dono/*`), e o
**Valor** pede um nome.

**GitHub.** Na tela **Coletor** de um computador que tenha o `gh` logado, marque **GitHub**. O coletor lê a cada
2 minutos os PRs que esperam a sua revisão, os seus PRs abertos (com o CI e as revisões), as issues atribuídas a
você e as notificações não lidas. Ele só lê: nada muda no GitHub. Depois ponha os widgets **GitHub · …** na tela
(o modelo **Dev** já traz). Quando chega um PR para revisar, o tablet toca um aviso (dá para desligar nos Ajustes).

**Valor (webhook).** Ponha um widget **Valor** na tela, dê um nome a ele (por exemplo `vendas`) e mande o valor de
qualquer computador ligado ao servidor:

```sh
mirante push vendas 1284          # número: aparece grande, com um gráfico dos últimos 60
mirante push deploy "v2.4 no ar"  # texto: aparece como está
mirante push vendas ""            # apaga
```

Sem o `mirante`, dá para usar o `curl` com o token do coletor (o de `agent.json`):
`curl -H "Authorization: Bearer TOKEN" -d '{"key":"vendas","value":"1284"}' https://servidor/agent/v1/values`.

**Exemplo: aviso de fim de tarefa do Claude Code.** O script
[`docs/exemplos/claude-fim-de-tarefa.sh`](exemplos/claude-fim-de-tarefa.sh) é um gancho `Stop`: quando o Claude
termina de responder, o widget Valor `ultima-tarefa` mostra o projeto, a hora e o começo da resposta
(`api-pagamentos 14:32 · Os testes passaram e o PR está aberto…`). Copie o script para `~/.local/bin/` e acrescente
em `~/.claude/settings.json`, dentro de `"hooks"`:

```json
"Stop": [{ "hooks": [{ "type": "command", "command": "~/.local/bin/claude-fim-de-tarefa.sh" }] }]
```

Se já existe uma entrada `Stop`, acrescente o gancho na lista dela. O script precisa do `jq`, nunca atrasa o Claude
Code e, com `MIRANTE_SO_PROJETO=1`, manda só o projeto e a hora (sem o texto da resposta).

**Outros widgets.**
- **Sessões de IA com filtro:** no ajuste (⋯), escolha só alguns projetos (`api-*, app-receitas`; `!teste-*` tira),
  provedores (`claude, codex`) ou computadores, e dê um título. Dá para ter vários quadros de sessões, cada um com
  o seu filtro; vazio mostra tudo.
- **Status externo:** lê pelo servidor, a cada 3 minutos, as páginas de status públicas de Anthropic, OpenAI e
  GitHub (no ajuste dá para escolher também cloudflare, vercel, supabase e npm). Toca o aviso de serviço com
  problema quando algum sai do ar.
- **Pomodoro:** foco e pausa (25 e 5 minutos), com som no fim. Toque no tempo (ou em "ajustar") para escolher os
  minutos ali mesmo; durante o foco, **+5 min** estende o ciclo atual. O tempo fica no próprio tablet.
- **Calendário por dias:** os próximos dias lado a lado (3, 5 ou 7, pelo tamanho, ou até 14 no ajuste), com os
  compromissos de cada um; eventos de dia inteiro aparecem como faixas coloridas. Toque num evento para os detalhes.
- **Notas:** uma lista de coisas para fazer, guardada no servidor; toque num item para marcar como feito.
- **Baterias:** a carga dos periféricos sem fio ligados a cada computador (mouse, teclado, fone, controle…), a mesma
  que o sistema mostra: `pmset` e `system_profiler` no Mac, UPower no Linux. AirPods aparecem com cada lado e o
  estojo. Não pede permissão, e só o nome, o tipo e a carga vão para o servidor. O tablet avisa quando um chega a 20%
  e a 10% (Ajustes → Bateria fraca). Alguns aparelhos não informam a carga ao computador e não aparecem. Para
  desligar, desmarque a opção na tela **Coletor**.
- **Música tocando:** na tela **Coletor** do Mac, marque **Música tocando**. Mostra o que toca no Spotify ou no
  Música, com tocar/pausar e próxima. Na primeira vez o Mac pede permissão de Automação para o Mirante.
- **Relógios do mundo:** no ajuste, as cidades no formato `Nome=fuso`, como
  `Lisboa=Europe/Lisbon, Nova York=America/New_York`.

**Atualizar.** Em **Versão e atualização**, a página mostra a versão deste computador e a publicada no GitHub, com
as novidades. **Atualizar** baixa a versão, confere a soma SHA-256, troca o programa (o anterior fica ao lado, com
`.prev`), assina no Mac quando há o certificado Mirante Local e reinicia o servidor e o coletor. **Voltar para…**
desfaz. Cada computador atualiza pela própria página; o tablet recarrega sozinho.

## 5. Ferramentas de IA

Na tela **Ferramentas de IA**, cada ferramenta mostra a mudança exata no arquivo dela antes de gravar; uma cópia do
arquivo anterior fica ao lado (`.mirante-bak`).

| Ferramenta | Sessões | Autorizar pelo tablet | Arquivo |
|---|---|---|---|
| Claude Code | lidas sozinhas | sim (gancho `PermissionRequest`) | `~/.claude/settings.json` |
| Codex | lidas sozinhas | sim (gancho `PermissionRequest`) | `~/.codex/hooks.json` |
| Gemini CLI | pelos ganchos | não | `~/.gemini/settings.json` |
| GitHub Copilot CLI | pelos ganchos | não | `~/.copilot/hooks/mirante.json` |
| Grok Build | pelos ganchos | não | `~/.grok/hooks/mirante.json` |
| Cursor (Agents Window) | pelos ganchos, sem "esperando você" | não | `~/.cursor/hooks.json` |
| Antigravity (terminal) | pelos ganchos, sem "esperando você" | não | `~/.gemini/config/hooks.json` |

Só o Claude Code e o Codex têm um gancho que roda apenas quando a ferramenta vai pedir permissão e que pode
responder. Nas outras, o gancho roda antes de toda ação ou o "permitir" dele não dispensa a pergunta; por isso o
Mirante só acompanha as sessões delas.

- **Codex:** depois de gravar, abra o Codex e aprove o gancho novo em `/hooks`; o Codex só roda ganchos revisados.
- **Perguntas:** quando o Claude Code faz uma pergunta com opções, ela aparece no tablet (com som); a resposta é
  dada no computador, e o botão da sessão traz a janela.
- **Outros modelos no Claude Code:** DeepSeek, Kimi, GLM e outros com API compatível com a da Anthropic rodam dentro
  do Claude Code (`ANTHROPIC_BASE_URL` e `ANTHROPIC_AUTH_TOKEN`, conforme a documentação de cada um) e aparecem como
  sessões do Claude Code; os anéis de limite do Claude não valem para eles.

O gancho de autorização espera a resposta do tablet por até `approvalTimeoutSec` (padrão 540 s). Sem resposta, com o
servidor fora do ar ou sem configuração, ele não responde nada e o pedido segue no terminal, como sem o Mirante. Ele
só permite uma vez ou nega; nunca grava "sempre permitir". Os ganchos de sessão desistem em 3 segundos e nunca
seguram a ferramenta.

## Permissões do Mac

O deck, os controles de reunião e o "trazer a janela" pedem, em Ajustes do Sistema → Privacidade e Segurança:
**Acessibilidade** (atalhos de teclado e Zoom; adicione `~/.local/bin/mirante`) e **Automação** (Google Chrome para o
Meet; iTerm ou Terminal para trazer a janela de uma sessão). A tela **Permissões do Mac** mostra o estado de cada uma,
verificado pelo próprio coletor, e abre o painel certo. Para ler o estado do microfone no Meet, ligue no Chrome:
Visualizar → Desenvolvedor → Permitir JavaScript de Eventos da Apple.

O macOS amarra essas permissões à assinatura do executável. Por isso o instalador (ou `mirante sign`, ou a tela
**Assinatura do Mac**) cria uma vez um certificado de assinatura próprio nas Chaves do Mac ("Mirante Local", não
marcado como confiável) e assina o binário com ele. Depois da primeira versão assinada, conceda as permissões mais
uma vez; as versões seguintes as mantêm. O `make build` também assina quando encontra o certificado.

## Referência: terminal

Tudo o que a página faz também existe em comandos (veja `mirante` sem argumentos):

```sh
mirante server init                          # cria ~/.config/mirante/server.json (0600)
mirante server add-agent ID NOME             # registra um computador e mostra o token (uma vez só)
mirante server calendar add NOME "#cor"      # pede o endereço iCal secreto pela entrada padrão
mirante server calendar rm NOME | ls
mirante server trello key                    # pede a chave e o token
mirante server weather "Sua cidade"
mirante server check add NOME https://endereço [texto]
mirante server check rm NOME | ls
mirante pair                                 # código de pareamento do tablet
mirante sign                                 # assina o binário no Mac
mirante push NOME VALOR                      # mostra um valor no widget Valor do tablet
```

Arquivos: `~/.config/mirante/server.json` (servidor), `~/.config/mirante/agent.json` (coletor; veja
`config/agent.example.json`), `~/.config/mirante/tls/` (certificados da rede de casa), `~/.local/state/mirante/`
(aparelhos pareados, histórico dos limites, permissões verificadas pelo coletor). Serviços: `deploy/` tem os modelos
de systemd (Linux) e LaunchAgent (Mac) que a página instala.

Com o Tailscale em modo userspace no Mac, o coletor usa `"proxy": "socks5://localhost:1055"` (a página detecta
sozinha). O quadro do Trello e as colunas ficam em `trello` no `server.json` (veja `config/server.example.json`).

## Publicar uma versão

```sh
git tag v0.2.0 && git push origin v0.2.0
```

O GitHub Actions roda os testes, compila os quatro binários e publica a versão com as somas SHA-256
(`.github/workflows/versoes.yml`).
