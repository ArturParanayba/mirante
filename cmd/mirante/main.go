// Command mirante is the Mirante server, the collector (agent) and the permission hook, in one binary.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/ArturParanayba/mirante/internal/agent"
	"github.com/ArturParanayba/mirante/internal/server"
)

const usage = `Mirante %s

  mirante server                    roda o servidor (painel do iPad)
  mirante server init               cria ~/.config/mirante/server.json
  mirante server add-agent ID NOME  registra um computador e mostra o token dele
  mirante server calendar add NOME #COR   adiciona uma agenda (pede o endereço iCal secreto)
  mirante server calendar rm NOME         remove uma agenda
  mirante server calendar ls              lista as agendas (sem os endereços)
  mirante server trello key               guarda a chave e o token do Trello (pede os dois)
  mirante server weather CIDADE           mostra o clima dessa cidade no relógio
  mirante server check add NOME URL [TEXTO]  vigia um site (verde enquanto responde e mostra TEXTO)
  mirante server check rm NOME | ls       remove ou lista os sites vigiados
  mirante pair                      gera um código para parear o iPad (vale 10 min, uma vez)
  mirante agent                     roda o coletor deste computador
  mirante hook claude|codex         hook PermissionRequest (lê o pedido na entrada padrão)
  mirante version
`

func main() {
	log.SetFlags(log.Ldate | log.Ltime)
	if len(os.Args) < 2 {
		fmt.Printf(usage, agent.Version)
		os.Exit(2)
	}
	// only the long-running commands catch signals; the hook must die at once when Claude Code or Codex stops it
	run := func(f func(context.Context) error) error {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return f(ctx)
	}
	var err error
	switch a := os.Args[1:]; {
	case len(a) == 1 && a[0] == "server":
		err = run(server.Run)
	case len(a) == 2 && a[0] == "server" && a[1] == "init":
		err = server.Init()
	case len(a) == 4 && a[0] == "server" && a[1] == "add-agent":
		err = server.AddAgent(a[2], a[3])
	case len(a) == 5 && a[0] == "server" && a[1] == "calendar" && a[2] == "add":
		err = server.AddCalendar(a[3], a[4])
	case len(a) == 4 && a[0] == "server" && a[1] == "calendar" && a[2] == "rm":
		err = server.RemoveCalendar(a[3])
	case len(a) == 3 && a[0] == "server" && a[1] == "calendar" && a[2] == "ls":
		err = server.ListCalendars()
	case len(a) == 3 && a[0] == "server" && a[1] == "trello" && a[2] == "key":
		err = server.SetTrelloKey()
	case len(a) == 3 && a[0] == "server" && a[1] == "weather":
		err = server.SetWeather(a[2])
	case (len(a) == 5 || len(a) == 6) && a[0] == "server" && a[1] == "check" && a[2] == "add":
		expect := ""
		if len(a) == 6 {
			expect = a[5]
		}
		err = server.AddCheck(a[3], a[4], expect)
	case len(a) == 4 && a[0] == "server" && a[1] == "check" && a[2] == "rm":
		err = server.RemoveCheck(a[3])
	case len(a) == 3 && a[0] == "server" && a[1] == "check" && a[2] == "ls":
		err = server.ListChecks()
	case len(a) == 1 && a[0] == "pair":
		var code string
		if code, err = server.NewPairCode(); err == nil {
			fmt.Printf("Código de pareamento: %s\nAbra o Mirante no iPad e digite o código. Vale por 10 minutos, uma vez.\n", code)
		}
	case len(a) == 1 && a[0] == "agent":
		err = run(agent.Run)
	case len(a) == 2 && a[0] == "hook" && (a[1] == "claude" || a[1] == "codex"):
		os.Exit(agent.Hook(a[1]))
	case len(a) == 1 && a[0] == "version":
		fmt.Println(agent.Version)
	default:
		fmt.Printf(usage, agent.Version)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "mirante:", err)
		os.Exit(1)
	}
}
