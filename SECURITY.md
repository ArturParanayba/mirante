# Segurança

O Mirante pode abrir apps, mandar atalhos de teclado e aprovar pedidos de permissão do Claude Code e do Codex.
Por isso, o desenho parte de quatro regras:

1. **Só a sua rede chega ao servidor.** Ele escuta apenas na interface do Tailscale (ou em `127.0.0.1`
   atrás do `tailscale serve`), nunca em `0.0.0.0`. Cada aparelho ainda precisa de um token de pareamento.
2. **O painel nunca manda um comando livre.** O iPad envia só o identificador de um botão. O que cada botão
   executa fica no arquivo de configuração do computador. Pelo iPad só é possível criar botões que abrem um app,
   um site ou mandam um atalho de teclado.
3. **Autorizações são de uso único.** O painel responde "permitir uma vez" ou "negar"; nunca grava uma regra
   de "sempre permitir". Sem resposta dentro do prazo, o pedido volta para o terminal.
4. **Segredos ficam fora do repositório.** Tokens (Trello, Google Agenda, pareamento) ficam em
   `~/.config/mirante/`, com permissão `0600`. O repositório tem só exemplos (`*.example`).

O Mirante não envia telemetria. As únicas chamadas para fora são as que você configurar
(API do Trello, endereço iCal da agenda, API de uso do Claude).

## Como relatar uma vulnerabilidade

Use o relato privado de vulnerabilidades do GitHub (aba **Security → Report a vulnerability**).
Não abra issue pública e não inclua tokens, endereços iCal ou dados pessoais no relato.
