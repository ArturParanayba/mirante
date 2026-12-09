# Instalação

O Mirante é um executável só (`mirante`), com três papéis:

| Papel | Onde roda | O que faz |
|---|---|---|
| `mirante server` | um computador sempre ligado | serve o painel ao iPad e junta os dados |
| `mirante agent` | cada computador | envia métricas, sessões, limites e reunião; executa os botões do deck |
| `mirante hook claude\|codex` | cada computador | leva os pedidos de permissão ao iPad |

## 1. Compilar

```sh
make build   # bin/mirante-darwin-arm64 e bin/mirante-linux-amd64
```

## 2. Servidor

```sh
install -m 755 bin/mirante-linux-amd64 ~/.local/bin/mirante
mirante server init                       # cria ~/.config/mirante/server.json (0600)
mirante server add-agent linux servidor   # mostra o token deste computador (uma vez só)
mirante server add-agent mac "Mac mini"
```

Agendas: para cada uma, rode `mirante server calendar add NOME "#cor"` e cole o endereço secreto no formato iCal
quando ele pedir (no Google Agenda: Configurações → a agenda → Integrar agenda → Endereço secreto no formato iCal).
O endereço é lido da entrada padrão para não ficar no histórico do terminal. `mirante server calendar ls` lista as
agendas sem mostrar os endereços; `mirante server calendar rm NOME` remove. Reinicie o servidor depois.

Trello: crie uma chave em trello.com/power-ups/admin (um Power-Up novo → API key), gere o token pelo link "Token"
ao lado da chave e rode `mirante server trello key` para colar os dois. O quadro e as colunas ficam em `trello`, no
`server.json` (veja `config/server.example.json`). O servidor escuta só em `127.0.0.1` ou num IP do Tailscale; ele recusa `0.0.0.0`.

Clima: `mirante server weather "Sua cidade"` procura a cidade no Open-Meteo (sem chave) e guarda a latitude e a
longitude; a previsão aparece embaixo da data.

Sites vigiados: `mirante server check add NOME https://endereço [texto]` faz o servidor abrir o endereço a cada
minuto. Fica verde enquanto responde sem erro (e mostra o texto, quando você passa um, como `'"status":"ok"'` de um
health check); uma falha deixa amarelo, duas seguidas, vermelho. `check ls` lista e `check rm NOME` remove.

Publique na sua rede Tailscale, com HTTPS (precisa de "HTTPS Certificates" ligado no painel do Tailscale):

```sh
tailscale serve --bg --https=443 http://127.0.0.1:8787
```

Se outra coisa já usa a porta 443 no servidor (um OpenVPN Access Server, por exemplo), use outra: `--https=8443`, e o
endereço passa a ser `https://servidor.sua-rede.ts.net:8443`.

Sem HTTPS, use `"listen": "100.x.y.z:8787"` (o IP do Tailscale do servidor) e `"secureCookie": false`. O tráfego
continua cifrado pelo WireGuard do Tailscale.

Serviço: copie `deploy/mirante-server.service` para `~/.config/systemd/user/` e rode
`systemctl --user enable --now mirante-server`.

## 3. Coletor em cada computador

Crie `~/.config/mirante/agent.json` (modo 0600; veja `config/agent.example.json`) com o endereço do servidor e o
token do computador. No Mac com o Tailscale em modo userspace, use `"proxy": "socks5://localhost:1055"`.

- Linux: `deploy/mirante-agent.service`.
- Mac: `deploy/com.mirante.agent.plist` em `~/Library/LaunchAgents/`, depois
  `launchctl bootstrap gui/$(id -u) ~/Library/LaunchAgents/com.mirante.agent.plist`.

Serviços: o coletor resume os containers do Docker quando ele está instalado (desligue com `"docker": false`) e
mostra a última execução do GitHub Actions dos repositórios em `"ci": ["dono/repositório"]`, usando o `gh` já
autenticado no computador.

No Mac, o deck e os controles de reunião pedem duas permissões em Ajustes do Sistema → Privacidade e Segurança:
**Acessibilidade** (atalhos de teclado e Zoom; adicione `~/.local/bin/mirante`) e **Automação** (Google Chrome para o
Meet; iTerm ou Terminal para trazer a janela de uma sessão). Para ler o estado do microfone no Meet, ligue no Chrome:
Visualizar → Desenvolvedor → Permitir JavaScript de Eventos da Apple.

O macOS amarra essas permissões à assinatura do executável. A assinatura padrão do Go muda a cada versão, então as
permissões se perdem em toda atualização. Para evitar isso, crie uma vez um certificado próprio de assinatura nas Chaves
do Mac; o `make build` passa a assinar com ele quando o encontra:

```sh
cd "$(mktemp -d)" && umask 077
printf '[req]\ndistinguished_name=dn\nx509_extensions=ext\nprompt=no\n[dn]\nCN=Mirante Local\n[ext]\nbasicConstraints=critical,CA:false\nkeyUsage=critical,digitalSignature\nextendedKeyUsage=critical,codeSigning\n' > cfg
/usr/bin/openssl req -x509 -newkey rsa:2048 -nodes -keyout key.pem -out cert.pem -days 3650 -config cfg
PW=$(/usr/bin/openssl rand -hex 16)
/usr/bin/openssl pkcs12 -export -inkey key.pem -in cert.pem -name "Mirante Local" -out id.p12 -passout pass:$PW
security import id.p12 -k ~/Library/Keychains/login.keychain-db -P "$PW" -T /usr/bin/codesign
rm -f key.pem id.p12
```

O certificado não precisa ser marcado como confiável. Depois da primeira versão assinada, conceda as permissões mais uma
vez; as versões seguintes as mantêm.

## 4. Parear o iPad

1. Abra o endereço do servidor no Safari e use Compartilhar → Adicionar à Tela de Início.
2. Abra o Mirante pela Tela de Início.
3. No servidor, rode `mirante pair` e digite o código (vale 10 minutos, uma vez).

## 5. Autorizações do Claude Code e do Codex

Claude Code, em `~/.claude/settings.json`:

```json
{ "hooks": { "PermissionRequest": [ { "matcher": "*", "hooks": [
  { "type": "command", "command": "/caminho/para/mirante hook claude", "timeout": 600 } ] } ] } }
```

Codex, em `~/.codex/hooks.json`, o mesmo bloco com `mirante hook codex`.

O hook espera a resposta do iPad por até `approvalTimeoutSec` (padrão 540 s). Sem resposta, com o servidor fora do ar
ou sem configuração, ele não responde nada e o pedido segue no terminal, como sem o Mirante. Ele só permite uma vez
ou nega; nunca grava "sempre permitir".
