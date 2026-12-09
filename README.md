<p align="center"><img src="assets/social-preview.png" alt="Mirante: seu painel de mesa no iPad" width="860"></p>

**Mirante** transforma um iPad num painel de mesa para quem trabalha com agentes de IA. Numa tela só:
pedidos de autorização do Claude Code e do Codex com **Permitir / Negar**, sessões ativas nos seus computadores,
limites de uso, agenda, controles de reunião, tarefas do Trello e um deck de atalhos que abre apps no computador.

> **Status:** primeira versão funcional (0.1). Instalação em [docs/instalacao.md](docs/instalacao.md).

| Painel | Deck de atalhos | Tarefas |
|---|---|---|
| ![Painel](assets/screenshots/painel.png) | ![Deck](assets/screenshots/deck.png) | ![Roadmap](assets/screenshots/roadmap.png) |

## O que mostra

- **Autorizações:** o comando completo, a pasta, o que o agente estava fazendo e os botões Permitir uma vez / Negar.
  Sem resposta, o pedido volta para o terminal.
- **Sessões de IA:** o que precisa de você, o que terminou, o que está trabalhando; modelo, tokens, contexto e
  últimas ferramentas.
- **Limites:** janelas de 5 horas e semanal do Claude e do Codex, com a projeção do ritmo atual.
- **Computadores:** CPU, memória, swap, discos, rede e processos.
- **Agenda:** Google Agenda de várias contas, com a próxima reunião e controles de microfone, câmera e saída
  durante chamadas no Meet ou no Zoom.
- **Tarefas:** um quadro do Trello em colunas ou por prazo.
- **Avisos:** som e a tela piscando quando chega um pedido de autorização, quando uma sessão termina, quando uma
  reunião vai começar ou quando um serviço cai.
- **Serviços:** containers do Docker, a última execução do CI de cada repositório e sites vigiados, em bolinhas.
- **Clima e modo noite:** a previsão embaixo do relógio; à noite, um relógio escuro que some quando algo precisa de você.
- **Deck:** botões grandes que abrem apps, sites, projetos e atalhos de teclado no computador.

Toque em qualquer card para ver os detalhes.

## Como funciona

```text
 iPad (Safari, tela cheia)
        │  HTTPS dentro da sua rede Tailscale
        ▼
 servidor Mirante (Go) ──── Trello, Google Agenda (iCal)
        ▲
        │  coletores enviam métricas, sessões e pedidos
 ┌──────┴───────┐
 coletor (Mac)  coletor (Linux)
   hooks do Claude Code / Codex, métricas, deck
```

- **Servidor e coletor em Go:** um executável cada, sem runtime instalado e com pouca memória (meta: menos de
  40 MB somando os dois numa máquina).
- **Interface em HTML e JavaScript puro**, sem framework; o iPad desenha a tela, os computadores só mandam dados.

## Segurança

Veja [SECURITY.md](SECURITY.md). Em resumo: o servidor só é alcançável pela sua rede Tailscale; o iPad nunca manda
um comando livre, só o identificador de um botão; autorizações são de uso único; segredos ficam fora do repositório.

## Modo demonstração

Abra `web/index.html` direto do disco (ou com `?demo` no endereço): a página usa dados de exemplo.
Deslize para os lados (ou use as setas) para trocar de página; `#deck` e `#tarefas` no fim do endereço abrem direto nessas páginas.

## Consumo

Medido num Mac mini M4: o coletor usa cerca de 17 MB de memória e o servidor 13 MB, com CPU perto de zero.

## Créditos e licença

Visual inspirado no [PhoneBox](https://github.com/ersinkoc/phonebox) (MIT). Detalhes em [NOTICE.md](NOTICE.md).
Licença [MIT](LICENSE).
