# Segurança

O Mirante pode abrir apps, mandar atalhos de teclado e aprovar pedidos de permissão do Claude Code e do Codex.
Por isso, o desenho parte de cinco regras:

1. **Só a sua rede chega ao servidor.** Ele escuta apenas na interface do Tailscale (ou em `127.0.0.1`
   atrás do `tailscale serve`) ou, no modo rede de casa, num único endereço privado da rede local; nunca em
   `0.0.0.0`. Cada aparelho ainda precisa de um token de pareamento. Na rede de casa com HTTPS, o certificado é
   assinado por uma autoridade criada no próprio servidor; os computadores a aceitam só se a impressão digital
   bater com a do convite.
2. **O painel nunca manda um comando livre.** O tablet envia só o identificador de um botão. O que cada botão
   executa fica no arquivo de configuração do computador. Pelo tablet só é possível criar botões que abrem um app,
   um site ou mandam um atalho de teclado, e arrumar a tela: o layout só diz qual widget fica onde, e o servidor
   recusa qualquer tipo de widget ou ajuste que não conheça. Os controles de música só tocam, pausam e trocam de
   faixa; "abrir no computador" só abre endereços que o próprio servidor recebeu do GitHub.
3. **A configuração só se faz no próprio computador.** A página `mirante setup` escuta só em `127.0.0.1`, numa porta
   aleatória, exige a chave de uso único do link, recusa outros endereços (`Host`) e outras origens, e fecha depois
   de 30 minutos sem uso. Ela também não cria botões de comando, e mostra a mudança exata antes de gravar ganchos
   nos arquivos das ferramentas de IA.
4. **O tablet não inventa regras de permissão.** O painel responde "permitir uma vez", "negar" ou "sempre
   permitir", e o "sempre permitir" só aceita uma das regras que o próprio Claude Code sugeriu para aquele pedido
   (as mesmas do "Sim, e não perguntar de novo" do terminal). As sugestões ficam no gancho, no computador; o tablet
   escolhe pelo número, e o servidor recusa um número que não foi oferecido. Sugestões que ampliam demais o acesso
   (trocar o modo de permissão, apagar ou substituir regras) nunca aparecem no tablet. Sem resposta dentro do prazo,
   o pedido volta para o terminal.
5. **Internet só se você abrir.** Por padrão o painel só existe no Tailscale ou na rede de casa. Com "Abrir para a
   internet" (Tailscale Funnel), quem não tem um tablet pareado só vê a tela de pareamento; um código só pareia pela
   internet se foi gerado para isso; um tablet removido perde o acesso em segundos; e dá para deixar a internet só
   para ver (sem autorizações nem comandos). O servidor reconhece um pedido da internet pelo cabeçalho
   `Tailscale-Funnel-Request`, que só o tailscaled põe (e apaga se o cliente mandar).
6. **Segredos ficam fora do repositório.** Tokens (Trello, Google Agenda, pareamento) ficam em
   `~/.config/mirante/`, com permissão `0600`. O repositório tem só exemplos (`*.example`).

O Mirante não envia telemetria. As únicas chamadas para fora são as que você configurar
(API do Trello, endereço iCal da agenda, API de uso do Claude, clima do Open-Meteo, sites vigiados, páginas de
status públicas do widget Status externo, sempre de uma lista fixa, e o GitHub pelo `gh`, só leitura).

## Como relatar uma vulnerabilidade

Use o relato privado de vulnerabilidades do GitHub (aba **Security → Report a vulnerability**).
Não abra issue pública e não inclua tokens, endereços iCal ou dados pessoais no relato.
