package server

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"habit-idle/internal/core"
	"habit-idle/internal/db"
)

const backupApp = "habit-idle"

type backup struct {
	App      string            `json:"app"`
	Version  int               `json:"version"`
	Settings map[string]string `json:"settings"`
	Habits   []core.Habit      `json:"habits"`
	Checks   []core.Touch      `json:"checks"`
	Pulls    []db.Pull         `json:"pulls"` // a versão 1 (jogo da torre) não tem
}

// Export monta o backup completo (o mesmo do GET /api/backup).
func Export(d *sql.DB) (any, error) {
	a, err := db.ReadAll(d)
	if err != nil {
		return nil, err
	}
	delete(a.Settings, "lastSeen")
	return backup{App: backupApp, Version: 2, Settings: a.Settings, Habits: a.Habits, Checks: a.Touches, Pulls: a.Pulls}, nil
}

func (s *srv) exportBackup(w http.ResponseWriter, r *http.Request) {
	b, err := Export(s.DB)
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="habit-idle-`+s.Now().Format("2006-01-02")+`.json"`)
	writeJSON(w, http.StatusOK, b)
}

// importBackup troca tudo pelo conteúdo do arquivo, numa transação só.
func (s *srv) importBackup(w http.ResponseWriter, r *http.Request) {
	var b backup
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil || b.App != backupApp || b.Version < 1 || b.Version > 2 {
		badRequest(w, "arquivo de backup inválido")
		return
	}
	// Ajuste inválido derrubaria todas as rotas depois de importado.
	if _, err := calendarOf(withDefaults(b.Settings)); err != nil {
		badRequest(w, "ajustes do backup inválidos: "+err.Error())
		return
	}
	if err := db.ReplaceAll(s.DB, db.All{Settings: b.Settings, Habits: b.Habits, Touches: b.Checks, Pulls: b.Pulls}); err != nil {
		badRequest(w, "não deu para importar: "+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
