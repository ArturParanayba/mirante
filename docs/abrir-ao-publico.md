# Antes de tornar o repositório público

O repositório nasce privado. Antes de mudar a visibilidade:

- [ ] Rodar `gitleaks git --redact .` no histórico inteiro e conferir que não há segredo.
- [ ] Procurar dados pessoais no histórico: nomes de clientes, caminhos de disco, hostnames, IPs do Tailscale,
      endereços iCal, nomes de quadros do Trello (`git log -p | grep -i ...`).
- [ ] Conferir que `config.json` e afins nunca foram commitados (`git log --all -- '*config*.json'`).
- [ ] Revisar o README, as capturas de tela e o `NOTICE.md`.

Logo depois de tornar público, em **Settings → Code security**:

- [ ] Ligar **Secret scanning** e **Push protection**.
- [ ] Ligar **Private vulnerability reporting** (o `SECURITY.md` aponta para ele).
- [ ] Ligar **Dependabot alerts** e **security updates**.
- [ ] Proteger a branch `main`: exigir pull request e o check "Varredura de segredos".
- [ ] Em Settings → General, usar a imagem `assets/social-preview.png` como prévia social.
