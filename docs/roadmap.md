# Roteiro

O que falta para outras pessoas usarem o Mirante sem terminal, com ou sem VPN, e com qualquer ferramenta de IA.
Marque `[x]` ao terminar.

## 1. Instalação sem compilar

- [ ] Versões prontas (Mac arm64/amd64, Linux amd64/arm64) publicadas a cada tag, com somas SHA-256.
- [ ] `install.sh`: baixa a versão certa, confere a soma, instala em `~/.local/bin` e abre `mirante setup`.
- [ ] Mac: criar o certificado local de assinatura e assinar o binário na instalação (as permissões sobrevivem às
      atualizações).
- [ ] Decidir onde ficam as versões enquanto o repositório for privado.
- [ ] Depois: atualizar pela própria página de configuração.

## 2. Página de configuração (`mirante setup`)

Página local (só `127.0.0.1`, porta aleatória, senha de uso único no link), servida pelo mesmo binário, usando as
mesmas funções dos comandos de terminal. A configuração nunca é feita pelo iPad.

- [ ] Escolha do papel: "só tenho este computador" (servidor e coletor juntos), "este é o servidor", "ligar a um
      servidor".
- [ ] Servidor: agendas (iCal), Trello (chave/token e escolha de quadro e colunas numa lista), clima, sites vigiados.
- [ ] Convite de computador: um código com endereço do servidor e token.
- [ ] Pareamento do iPad por QR code.
- [ ] Instalar o serviço (systemd no Linux, LaunchAgent no Mac).
- [ ] Coletor: código de convite, Docker, repositórios do GitHub Actions (lista do `gh`).
- [ ] Editor dos botões do deck (só app, link e atalho; nada de comandos livres).
- [ ] Ganchos das ferramentas de IA: mostrar a mudança exata no arquivo e gravar só depois de confirmar.
- [ ] Mac: lista de permissões (Acessibilidade, Automação) com estado e botão que abre o painel certo dos Ajustes.

## 3. Conexão com ou sem VPN

- [ ] Modo "rede de casa": escutar no IP da rede local (nunca `0.0.0.0`), nome `mirante.local`.
- [ ] Rede de casa com HTTPS opcional: certificado local e perfil para instalar no iPad.
- [ ] Sem HTTPS, avisar que a tela não fica acesa sozinha (usar Bloqueio Automático "Nunca").
- [ ] Modo Tailscale: verificar instalação e publicar o HTTPS com um botão.
- [ ] Depois: endereço público por túnel, com pareamento só local, limite de tentativas, revogação de iPads e opção de
      desligar autorizações vindas de fora.
- [ ] Mensagem clara no iPad: "iPad sem conexão" é diferente de "servidor sem internet".

## 4. Qualquer ferramenta de IA

Hoje o coletor lê Claude Code e Codex. O que importa é a ferramenta (o programa onde a sessão roda), não o modelo:
o Claude Code usado com outro modelo já aparece.

- [ ] Coletor com adaptadores: cada ferramenta informa sessões, limites (quando houver) e como trazer a janela.
- [ ] Cada adaptador declara nome, cor e ícone; o painel deixa de ter Claude e Codex fixos (cores, rótulos, limites,
      cartão de autorização).
- [ ] Gancho por ferramenta: `mirante hook <ferramenta>` traduz a entrada e a resposta de cada uma.
- [ ] Caminho genérico para ferramentas sem adaptador:
  - `mirante ask "texto"`: mostra a autorização no iPad e sai com 0 (permitir) ou 1 (negar), para qualquer
    ferramenta que aceite um comando antes de executar algo;
  - `mirante status wait|done|work`: para ganchos de notificação;
  - `mirante run -- <comando>`: acompanha uma ferramenta sem ganchos como sessão (rodando ou parada).
- [ ] Sessões a partir dos ganchos: início, fim, "terminou" e "esperando" chegam pelos ganchos de cada ferramenta,
      sem ler os arquivos internos dela. Trazer a janela pelo terminal do processo que chamou o gancho.

Levantamento (dez/2026). Conferir a documentação de cada ferramenta antes de escrever o adaptador.

| Ferramenta | Como | Dificuldade | Decisão |
|---|---|---|---|
| DeepSeek, Kimi, GLM e outros modelos com API compatível com a Anthropic | rodam dentro do Claude Code (`ANTHROPIC_BASE_URL`) | nenhuma | só documentar; esconder os limites que não se aplicam |
| Gemini CLI | gancho `BeforeTool` com `decision` allow/deny em `~/.gemini/settings.json`; eventos de sessão | fácil | primeira leva |
| GitHub Copilot CLI | ganchos `preToolUse`/`permissionRequest` em `~/.copilot/settings.json` | fácil | primeira leva |
| Grok Build (xAI) | ganchos `PreToolUse` no formato do Claude Code; lê também `.claude/settings.json` | fácil | primeira leva; identificar a ferramenta para não aparecer como Claude |
| Cursor | ganchos em `~/.cursor/hooks.json`; relatos de que só `deny` é respeitado | média | segunda leva: sessões e avisos; autorização só se `allow` funcionar |
| Antigravity CLI (`agy`) | tem ganchos, mas sem documentação oficial de permitir/negar | média | segunda leva, depois de testar |
| Antigravity (IDE) | sem ganchos de permissão | difícil | fora |
| OpenCode | plugin em JavaScript com eventos de permissão | média | depois |
| Limites de uso de outras ferramentas | sem API pública | difícil | fora |

- [ ] Limites: só para quem expõe; para uso por chave de API, talvez mostrar gasto em vez de limite.

## 5. Pendências menores

- [ ] Perguntas das sessões (AskUserQuestion) no iPad: destaque, som e botão de trazer a janela; responder pelo iPad
      se a ferramenta aceitar.
- [ ] Confirmar na próxima atualização do Mac que as permissões continuaram.
- [ ] Confirmar autorizações vindas do app Claude (não só do terminal).
- [ ] Windows (coletor e gancho).
- [ ] Tablets Android (Chrome): layout para telas 16:9 mais baixas (os cards dos computadores cortam em 1138×640),
      textos "iPad" viram "tablet", dica de instalação pelo menu do Chrome ("Instalar app"), testar em aparelho.
