<p align="center"><img src="assets/social-preview.png" alt="Mirante: seu painel de mesa no tablet" width="860"></p>

**Mirante** transforma um tablet (iPad ou Android) num painel de mesa para quem trabalha com agentes de IA. Numa
tela só: pedidos de autorização do Claude Code e do Codex com **Permitir / Negar**, sessões ativas nos seus
computadores (também Gemini CLI, Copilot CLI, Grok Build, Cursor e Antigravity), limites de uso, agenda, controles
de reunião, tarefas do Trello e um deck de atalhos que abre apps no computador.

```sh
curl -fsSL https://raw.githubusercontent.com/ArturParanayba/mirante/main/install.sh | sh
```

O instalador baixa a versão pronta para o seu Mac ou Linux e abre a **página de configuração**, onde todo o resto se
faz com cliques: conexão, tablets (por QR code), outros computadores (por convite), agendas, Trello, clima, sites,
deck e ganchos das ferramentas de IA. Detalhes em [docs/instalacao.md](docs/instalacao.md).

**Precisa de:** um computador sempre ligado para o servidor (Mac ou Linux), o coletor em cada computador que você
quer ver (Mac ou Linux) e um tablet com Safari (iPad) ou Chrome (Android). O Tailscale é opcional.

| Painel | Deck de atalhos | Tarefas |
|---|---|---|
| ![Painel](assets/screenshots/painel.png) | ![Deck](assets/screenshots/deck.png) | ![Roadmap](assets/screenshots/roadmap.png) |

## O que mostra

- **Autorizações:** o comando completo, a pasta, o que o agente estava fazendo e os botões Permitir uma vez / Negar.
  Sem resposta, o pedido volta para o terminal.
- **Sessões de IA:** o que precisa de você, o que terminou, o que está trabalhando; modelo, tokens, contexto e
  últimas ferramentas. Perguntas que a sessão fez aparecem no tablet, e um toque traz a janela da sessão no Mac.
  Claude Code e Codex são lidos sozinhos; Gemini CLI, Copilot CLI, Grok Build, Cursor e Antigravity (terminal)
  aparecem pelos ganchos (sem autorizar pelo tablet: essas ferramentas não permitem). Modelos usados dentro do
  Claude Code (DeepSeek, Kimi, GLM e outros com API compatível) já aparecem como sessões do Claude Code.
- **Limites:** janelas de 5 horas e semanal do Claude e do Codex, com a projeção do ritmo atual.
- **Computadores:** CPU, memória, swap, discos, rede e processos.
- **Agenda:** Google Agenda de várias contas, com a próxima reunião e controles de microfone, câmera e saída
  durante chamadas no Meet ou no Zoom.
- **Tarefas:** um quadro do Trello em colunas ou por prazo.
- **Avisos:** som e a tela piscando quando chega um pedido de autorização ou uma pergunta, quando uma sessão termina, quando uma
  reunião vai começar ou quando um serviço cai.
- **Serviços:** containers do Docker, a última execução do CI de cada repositório e sites vigiados, em bolinhas.
- **Clima e modo noite:** a previsão embaixo do relógio; à noite, um relógio escuro que some quando algo precisa de você.
- **Deck:** botões grandes que abrem apps, sites, projetos e atalhos de teclado no computador.
- **Tela do seu jeito:** páginas e colunas de widgets, em tamanho pequeno, médio ou grande, com modelos prontos
  (Padrão, Dev, Reuniões, Minimalista). Dá para arrumar no tablet (segure o dedo num card ou no espaço vazio) ou na página de
  configuração, arrastando.
- **GitHub:** PRs esperando a sua revisão (com aviso sonoro), seus PRs com o CI e as revisões, issues e
  notificações, pelo `gh` que já está logado no computador. Só leitura.
- **Qualquer número no tablet:** `mirante push vendas 1284` mostra o valor num widget, com um gráfico pequeno.
  Serve para script, cron ou CI.
- **De qualquer lugar:** pelo Tailscale ou, se quiser, pela internet sem VPN (Funnel), com pareamento protegido e
  remoção de tablets. Atualiza pela própria página de configuração.
- **Mais widgets:** status de Anthropic, OpenAI, GitHub e outros (com aviso quando caem), pomodoro, notas,
  a música que está tocando no Mac (com os controles), a bateria do mouse, do teclado e do fone sem fio e relógios
  de outras cidades.

Toque em qualquer card para ver os detalhes. O som só sai depois de um toque na tela (regra do navegador); em
os ajustes do tablet (ícone no topo) → **Testar som** dá para conferir o volume.

## Ferramentas de IA

| Ferramenta | Sessões | Esperando você | Autorizar pelo tablet |
|---|---|---|---|
| Claude Code | sim | sim | sim |
| Codex | sim | sim | sim |
| Gemini CLI, GitHub Copilot CLI, Grok Build | pelos ganchos | sim | não (a ferramenta não deixa) |
| Cursor (Agents Window), Antigravity (terminal) | pelos ganchos | não | não |
| DeepSeek, Kimi, GLM e outros dentro do Claude Code | como Claude Code | sim | sim |

Os ganchos são gravados pela página de configuração, que mostra a mudança no arquivo antes. Veja
[docs/instalacao.md](docs/instalacao.md#5-ferramentas-de-ia).

## Como funciona

```text
 tablet (Safari ou Chrome, tela cheia)
        │  HTTPS pelo Tailscale, ou só na rede de casa
        ▼
 servidor Mirante (Go) ──── Trello, Google Agenda (iCal)
        ▲
        │  coletores enviam métricas, sessões e pedidos
 ┌──────┴───────┐
 coletor (Mac)  coletor (Linux)
   ganchos das ferramentas de IA, métricas, deck
```

- **Servidor e coletor em Go:** um executável cada, sem runtime instalado e com pouca memória (meta: menos de
  40 MB somando os dois numa máquina).
- **Interface em HTML e JavaScript puro**, sem framework; o tablet desenha a tela, os computadores só mandam dados.

**Conexão:** pelo Tailscale (de qualquer lugar, cifrado, recomendado) ou só na rede de casa (sem VPN; com HTTPS por
um certificado local que o tablet instala uma vez, ou sem HTTPS).

## Segurança

Veja [SECURITY.md](SECURITY.md). Em resumo: o servidor só é alcançável pela sua rede Tailscale ou pela rede de casa
(nunca escuta em todas as interfaces); o tablet nunca manda um comando livre, só o identificador de um botão; a
configuração só se faz no próprio computador; autorizações são de uso único; segredos ficam fora do repositório.

## Modo demonstração

Abra `web/index.html` direto do disco (ou com `?demo` no endereço): a página usa dados de exemplo.
Deslize para os lados (ou use as setas) para trocar de página; `#deck` e `#tarefas` no fim do endereço abrem direto nessas páginas.

## Consumo

Medido num Mac mini M4: o coletor usa cerca de 17 MB de memória e o servidor 13 MB, com CPU perto de zero.

## Próximos passos

O que está feito e o que vem depois (Windows, endereço público, responder perguntas pelo tablet) fica em
[docs/roadmap.md](docs/roadmap.md).

## Créditos e licença

Visual inspirado no [PhoneBox](https://github.com/ersinkoc/phonebox) (MIT). Detalhes em [NOTICE.md](NOTICE.md).
Licença [MIT](LICENSE).
