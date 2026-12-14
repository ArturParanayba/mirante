#!/bin/sh
# Gancho "Stop" do Claude Code para o widget Valor do Mirante.
# Quando o Claude termina de responder, o tablet mostra o projeto, a hora e o começo da última resposta:
#   api-pagamentos 14:32 · Os testes passaram e o PR está aberto…
# No tablet, adicione o widget "Valor (webhook)" com o nome  ultima-tarefa  (ou o de MIRANTE_VALOR).
# Nunca atrapalha o Claude Code: não escreve nada na saída, não espera o servidor e sai sempre com 0.
# Precisa do jq. Variáveis opcionais: MIRANTE (caminho do programa), MIRANTE_VALOR (nome do valor),
# MIRANTE_SO_PROJETO=1 (não manda o texto da resposta, só o projeto e a hora).

MIRANTE=${MIRANTE:-$HOME/.local/bin/mirante}
NOME=${MIRANTE_VALOR:-ultima-tarefa}
command -v jq >/dev/null 2>&1 && [ -x "$MIRANTE" ] || exit 0

in=$(cat)
printf '%s' "$in" | jq -e 'type == "object"' >/dev/null 2>&1 || exit 0
proj=$(printf '%s' "$in" | jq -r '.cwd // empty' 2>/dev/null)
proj=${proj##*/}

msg=""
if [ "${MIRANTE_SO_PROJETO:-}" != 1 ]; then
  msg=$(printf '%s' "$in" | jq -r '.last_assistant_message // empty' 2>/dev/null)
  t=$(printf '%s' "$in" | jq -r '.transcript_path // empty' 2>/dev/null)
  if [ -z "$msg" ] && [ -f "$t" ]; then # versões sem last_assistant_message: lê a última resposta da conversa
    msg=$(tail -n 200 "$t" | jq -rs '[.[] | select(.type == "assistant") | .message.content[]? | select(.type == "text") | .text] | last // empty' 2>/dev/null)
  fi
  msg=$(printf '%s' "$msg" | tr '\n\t' '  ' | sed 's/  */ /g; s/^ //' | cut -c1-140)
fi

valor="${proj:-Claude Code} $(date +%H:%M)"
[ -n "$msg" ] && valor="$valor · $msg"
("$MIRANTE" push "$NOME" "$valor" >/dev/null 2>&1 &)
exit 0
