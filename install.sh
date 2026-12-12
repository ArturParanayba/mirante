#!/bin/sh
# Instala o Mirante: baixa a versão pronta para este computador, confere a soma SHA-256, instala em ~/.local/bin,
# assina no Mac (para as permissões sobreviverem às atualizações) e abre a página de configuração.
#
#   curl -fsSL https://raw.githubusercontent.com/ArturParanayba/mirante/main/install.sh | sh
#
# Variáveis: MIRANTE_VERSION (padrão: a mais nova), MIRANTE_DIR (padrão: ~/.local/bin), MIRANTE_NO_SETUP=1 (não abre
# a página), MIRANTE_REPO (dono/repositório). Com o `gh` autenticado, funciona também com o repositório privado.
set -eu

REPO="${MIRANTE_REPO:-ArturParanayba/mirante}"
VERSION="${MIRANTE_VERSION:-latest}"
DEST="${MIRANTE_DIR:-$HOME/.local/bin}"

say() { printf '%s\n' "$*" >&2; }
die() { say "mirante: $*"; exit 1; }

case "$(uname -s)" in
  Darwin) os=darwin ;;
  Linux) os=linux ;;
  *) die "sistema não suportado: $(uname -s) (só Mac e Linux por enquanto)" ;;
esac
case "$(uname -m)" in
  arm64 | aarch64) arch=arm64 ;;
  x86_64 | amd64) arch=amd64 ;;
  *) die "processador não suportado: $(uname -m)" ;;
esac
file="mirante-$os-$arch"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT INT TERM

say "Baixando $file ($VERSION)..."
if command -v gh >/dev/null 2>&1 && gh auth status >/dev/null 2>&1; then
  tag=""
  [ "$VERSION" = latest ] || tag="$VERSION"
  # shellcheck disable=SC2086
  gh release download $tag -R "$REPO" -p "$file" -p SHA256SUMS -D "$tmp" || die "não consegui baixar pelo gh"
else
  if [ "$VERSION" = latest ]; then base="https://github.com/$REPO/releases/latest/download"
  else base="https://github.com/$REPO/releases/download/$VERSION"; fi
  curl -fsSL -o "$tmp/$file" "$base/$file" || die "não consegui baixar $base/$file (se o repositório for privado, instale o gh, rode gh auth login e tente de novo)"
  curl -fsSL -o "$tmp/SHA256SUMS" "$base/SHA256SUMS" || die "não consegui baixar as somas SHA-256"
fi

want="$(awk -v f="$file" '$2 == f { print $1 }' "$tmp/SHA256SUMS")"
[ -n "$want" ] || die "$file não está em SHA256SUMS"
if command -v sha256sum >/dev/null 2>&1; then got="$(sha256sum "$tmp/$file" | awk '{ print $1 }')"
else got="$(shasum -a 256 "$tmp/$file" | awk '{ print $1 }')"; fi
[ "$want" = "$got" ] || die "a soma SHA-256 não confere: o arquivo baixado foi alterado ou corrompido"

mkdir -p "$DEST"
install -m 755 "$tmp/$file" "$DEST/mirante"
say "Instalado em $DEST/mirante ($("$DEST/mirante" version))."

if [ "$os" = darwin ]; then
  say "Assinando no Mac (a primeira vez cria o certificado \"Mirante Local\" nas Chaves)..."
  "$DEST/mirante" sign || say "Não consegui assinar; as permissões do Mac vão precisar ser refeitas a cada versão."
fi

case ":$PATH:" in
  *":$DEST:"*) ;;
  *) say "Dica: $DEST não está no PATH. Acrescente ao seu ~/.zshrc ou ~/.bashrc: export PATH=\"$DEST:\$PATH\"" ;;
esac

if [ "${MIRANTE_NO_SETUP:-}" != 1 ]; then
  say "Abrindo a página de configuração..."
  exec "$DEST/mirante" setup
fi
