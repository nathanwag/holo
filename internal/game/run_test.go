package game

import (
	"testing"
	"time"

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

// Oren começa às 08:00 com 3h de fôlego; a última visita foi na mesma hora.
func awayRecord() Record {
	return Record{
		Cal:      cal,
		Habits:   []core.Habit{daily(1, 180, "2026-11-01")},
		Touches:  []Touch{touch(1, "2026-11-19", "2026-11-19 08:00", true)},
		Events:   startWith("oren"),
		LastSeen: at("2026-11-19 08:00"),
	}
}

func TestDepoisDeUmTempoForaORetornoResumeOQueAconteceu(t *testing.T) {
	snap := Run(awayRecord(), at("2026-11-19 14:00"))
	a, g := snap.Away, snap.Game
	if !a.Show || g.Floor < 2 {
		t.Fatalf("mostrar %v, andar %d", a.Show, g.Floor)
	}
	// Tudo foi depois da visita: cada andar fechado paga 10 + 3 × andar.
	coins := 0
	for n := 1; n < g.Floor; n++ {
		coins += 10 + 3*n
	}
	if a.Floors != g.Floor-1 || a.Coins != coins {
		t.Fatalf("resumo %+v; andar %d, quer %d moedas", a, g.Floor, coins)
	}
}

func TestORetornoSoApareceDepoisDeMaisDe2hForaComAlgoNovo(t *testing.T) {
	cases := map[string]func(*Record) time.Time{
		"fora há 1h50":  func(r *Record) time.Time { r.LastSeen = at("2026-11-19 12:10"); return at("2026-11-19 14:00") },
		"nunca visitou": func(r *Record) time.Time { r.LastSeen = time.Time{}; return at("2026-11-19 14:00") },
		"nada aconteceu": func(r *Record) time.Time {
			r.LastSeen = at("2026-11-19 20:00") // o fôlego acabou às 11:00
			return at("2026-11-19 23:00")
		},
		"jogo não começou": func(r *Record) time.Time { r.Events = nil; return at("2026-11-19 14:00") },
	}
	for name, setup := range cases {
		r := awayRecord()
		if a := Run(r, setup(&r)).Away; a.Show {
			t.Errorf("%s: mostrou %+v", name, a)
		}
	}
}
