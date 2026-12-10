package game

import (
	"testing"

	"habit-idle/internal/core"
)

func TestStartComHeroiQueNaoExisteNaoComecaAGastarFolego(t *testing.T) {
	r := Record{
		Cal:     cal,
		Habits:  []core.Habit{daily(1, 180, "2026-11-01")},
		Touches: []Touch{touch(1, "2026-11-19", "2026-11-19 08:00", true)},
		Events: []Event{
			ev("2026-11-19 08:00", "start", map[string]string{"hero": "ninguem"}),
			ev("2026-11-19 10:00", "start", map[string]string{"hero": "oren"}),
		},
	}
	snap := Run(r, at("2026-11-19 10:00"))
	// As 3h do check ficam inteiras até o herói de verdade entrar.
	if !snap.Game.Started || snap.Folego.Balance != mins(180) {
		t.Fatalf("começou %v, saldo %v", snap.Game.Started, snap.Folego.Balance)
	}
}

func TestSemJogoComecadoOFolegoFicaGuardadoSemExplorar(t *testing.T) {
	r := Record{
		Cal:     cal,
		Habits:  []core.Habit{daily(1, 120, "2026-11-01"), daily(2, 60, "2026-11-01")},
		Touches: []Touch{touch(1, "2026-11-19", "2026-11-19 08:00", true)},
	}
	snap := Run(r, at("2026-11-19 10:00"))
	if snap.Exploring || snap.Folego.Balance != mins(120) {
		t.Fatalf("explorando %v, saldo %v", snap.Exploring, snap.Folego.Balance)
	}
	if snap.Missions != 2 || snap.Done != 1 || !snap.Bonus {
		t.Fatalf("missões %d, feitas %d, bônus %v", snap.Missions, snap.Done, snap.Bonus)
	}
}

func TestComJogoEFolegoOEsquadraoExplora(t *testing.T) {
	r := Record{
		Cal:     cal,
		Habits:  []core.Habit{daily(1, 120, "2026-11-01")},
		Touches: []Touch{touch(1, "2026-11-19", "2026-11-19 08:00", true)},
		Events:  startWith("oren"),
	}
	snap := Run(r, at("2026-11-19 09:00"))
	// Com uma missão só, completar o dia não vale bônus.
	if !snap.Exploring || snap.Bonus {
		t.Fatalf("explorando %v, bônus %v", snap.Exploring, snap.Bonus)
	}
}
