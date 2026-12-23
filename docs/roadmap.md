# Roteiro

O que falta para outras pessoas usarem o Mirante sem terminal, com ou sem VPN, e com qualquer ferramenta de IA.
Marque `[x]` ao terminar.

## 1. Instalação sem compilar

- [x] Versões prontas (Mac arm64/amd64, Linux amd64/arm64) publicadas a cada tag, com somas SHA-256.
- [x] `install.sh`: baixa a versão certa, confere a soma, instala em `~/.local/bin` e abre `mirante setup`.
- [x] Mac: criar o certificado local de assinatura e assinar o binário na instalação (as permissões sobrevivem às
      atualizações).
- [x] Decidir onde ficam as versões enquanto o repositório for privado: nas versões do GitHub; o `install.sh` baixa
      pelo `gh` enquanto o repositório for privado e por `curl` depois.
- [ ] Depois: atualizar pela própria página de configuração.

## 2. Página de configuração (`mirante setup`)

Página local (só `127.0.0.1`, porta aleatória, senha de uso único no link), servida pelo mesmo binário, usando as
mesmas funções dos comandos de terminal. A configuração nunca é feita pelo iPad.

- [x] Escolha do papel: "só tenho este computador" (servidor e coletor juntos), "este é o servidor", "ligar a um
      servidor".
- [x] Servidor: agendas (iCal), Trello (chave/token e escolha de quadro e colunas numa lista), clima, sites vigiados.
- [x] Convite de computador: um código com endereço do servidor e token.
- [x] Pareamento do iPad por QR code.
- [x] Instalar o serviço (systemd no Linux, LaunchAgent no Mac).
- [x] Coletor: código de convite, Docker, repositórios do GitHub Actions (lista do `gh`).
- [x] Editor dos botões do deck (só app, link e atalho; nada de comandos livres).
- [x] Ganchos das ferramentas de IA: mostrar a mudança exata no arquivo e gravar só depois de confirmar.
- [x] Mac: lista de permissões (Acessibilidade, Automação) com estado e botão que abre o painel certo dos Ajustes.

## 3. Conexão com ou sem VPN

- [x] Modo "rede de casa": escutar no IP da rede local (nunca `0.0.0.0`), nome `mirante.local`.
- [x] Rede de casa com HTTPS opcional: certificado local e perfil para instalar no iPad.
- [x] Sem HTTPS, avisar que a tela não fica acesa sozinha (usar Bloqueio Automático "Nunca").
- [x] Modo Tailscale: verificar instalação e publicar o HTTPS com um botão.
- [x] Acesso pela internet sem VPN (Tailscale Funnel), com pareamento pela internet só com código próprio, limite de
      tentativas, remoção de tablets e opção "pela internet, só ver".
- [x] Atualizar pela página de configuração (release do GitHub conferida pelo SHA256SUMS, assinada no Mac, com volta
      para a versão anterior).
- [x] Mensagem clara no iPad: "iPad sem conexão" é diferente de "servidor sem internet".

## 4. Qualquer ferramenta de IA

Hoje o coletor lê Claude Code e Codex. O que importa é a ferramenta (o programa onde a sessão roda), não o modelo:
o Claude Code usado com outro modelo já aparece.

- [x] Coletor com adaptadores: cada ferramenta informa sessões, limites (quando houver) e como trazer a janela.
- [x] Cada adaptador declara nome, cor e ícone; o painel deixa de ter Claude e Codex fixos (cores, rótulos, limites,
      cartão de autorização).
- [x] Gancho por ferramenta: `mirante hook <ferramenta>` traduz a entrada e a resposta de cada uma.
- [ ] Depois: caminho genérico para ferramentas sem adaptador:
  - `mirante ask "texto"`: mostra a autorização no iPad e sai com 0 (permitir) ou 1 (negar), para qualquer
    ferramenta que aceite um comando antes de executar algo;
  - `mirante status wait|done|work`: para ganchos de notificação;
  - `mirante run -- <comando>`: acompanha uma ferramenta sem ganchos como sessão (rodando ou parada).
- [x] Sessões a partir dos ganchos: início, fim, "terminou" e "esperando" chegam pelos ganchos de cada ferramenta,
      sem ler os arquivos internos dela. Trazer a janela pelo terminal do processo que chamou o gancho.

Levantamento (dez/2026). Conferir a documentação de cada ferramenta antes de escrever o adaptador.

| Ferramenta | Como | Dificuldade | Decisão |
|---|---|---|---|
| DeepSeek, Kimi, GLM e outros modelos com API compatível com a Anthropic | rodam dentro do Claude Code (`ANTHROPIC_BASE_URL`) | nenhuma | só documentar; esconder os limites que não se aplicam |
| Gemini CLI | `BeforeTool` roda antes de toda ação e o `allow` não dispensa a pergunta; `Notification` avisa a espera | fácil | feito: sessões e "esperando você" |
| GitHub Copilot CLI | `permissionRequest` roda em toda checagem, não só quando pergunta; `notification` avisa a espera | fácil | feito: sessões e "esperando você" |
| Grok Build (xAI) | `PreToolUse` com `allow` não aprova; lê também os ganchos do Claude Code e do Cursor | fácil | feito: sessões e "esperando você", sem duplicar |
| Cursor (agora Grok Build Agents Window) | ganchos de sessão e de fim de resposta; sem aviso de espera | média | feito: sessões |
| Antigravity CLI (`agy`) | ganchos de sessão e de fim (`fullyIdle`); sem permitir/negar | média | feito: sessões |
| Antigravity (IDE) | sem ganchos de permissão | difícil | fora |
| OpenCode | plugin em JavaScript com eventos de permissão | média | depois |
| Limites de uso de outras ferramentas | sem API pública | difícil | fora |

- [ ] Limites: só para quem expõe; para uso por chave de API, talvez mostrar gasto em vez de limite.

## 5. Pendências menores

- [x] Perguntas das sessões (AskUserQuestion) no iPad: destaque, som e botão de trazer a janela.
- [ ] Depois: responder a pergunta pelo tablet (o gancho do Claude Code ainda não aceita resposta).
- [x] Confirmar na próxima atualização do Mac que as permissões continuaram (confirmado ao trocar o binário assinado).
- [ ] Confirmar autorizações vindas do app Claude (não só do terminal).
- [ ] Windows (coletor e gancho).
- [x] Tablets Android (Chrome): layout para telas 16:9 mais baixas (os cards dos computadores cortam em 1138×640),
      textos "iPad" viram "tablet", dica de instalação pelo menu do Chrome ("Instalar app").
- [ ] Testar num tablet Android de verdade.

## 6. Widgets e conectores

O painel montado a partir de uma lista de widgets guardada no servidor, em colunas, editável no tablet e na página de
configuração. Pelo tablet só se mexe na arrumação; senhas e tokens de conectores só se configuram no computador.

- [x] Fase 1, base: catálogo de widgets, `layout.json` no servidor, os cards atuais viram widgets, páginas e colunas
      à escolha, tamanhos pequeno/médio/grande, modelos prontos (Padrão, Dev, Reuniões, Minimalista).
- [x] Fase 1, edição no tablet: toque longo num card ou Ajustes → Editar a tela; mover, mudar tamanho, remover,
      adicionar, páginas e colunas.
- [x] Fase 1, edição na página de configuração: arrastar entre colunas, tamanhos, páginas, modelos.
- [x] Fase 2, GitHub: PRs esperando sua revisão (com aviso), seus PRs com CI e revisões, issues atribuídas,
      notificações; pelo `gh` do coletor, sem token novo.
- [x] Fase 3, valor por webhook: `mirante push NOME VALOR`, com histórico e gráfico; o widget pode repetir.
- [x] Fase 3, outros widgets: status externo (páginas de status de Anthropic, OpenAI, GitHub, Cloudflare, Vercel,
      Supabase e npm), pomodoro, notas, música tocando (Spotify ou Música, no Mac) e relógios do mundo.
- [x] Bateria dos periféricos sem fio (Mac e Linux), com aviso em 20% e 10%.
- [ ] Fase 4: outros conectores conforme os pedidos nas issues (gasto de API, Slack, Home Assistant…).
