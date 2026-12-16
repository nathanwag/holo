package server

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"habit-idle/internal/core"
	"habit-idle/internal/db"
)

var defaults = map[string]string{"dayStart": "06:00", "tz": "America/Sao_Paulo", "remindAt": "22:00"}

func (s *srv) settings() (map[string]string, error) {
	got, err := db.Settings(s.DB)
	if err != nil {
		return nil, err
	}
	return withDefaults(got), nil
}

func withDefaults(got map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range defaults {
		out[k] = v
	}
	for k, v := range got {
		out[k] = v
	}
	return out
}

// loaded: tudo o que está gravado, com os ajustes já com os padrões.
type loaded struct {
	db.All
	set map[string]string
	cal core.Calendar
}

// read lê o banco inteiro de uma vez (é pouco: um usuário só).
func (s *srv) read() (loaded, error) {
	a, err := db.ReadAll(s.DB)
	if err != nil {
		return loaded{}, err
	}
	l := loaded{All: a, set: withDefaults(a.Settings)}
	l.cal, err = calendarOf(l.set)
	return l, err
}

func calendarOf(set map[string]string) (core.Calendar, error) {
	loc, err := time.LoadLocation(set["tz"])
	if err != nil {
		return core.Calendar{}, err
	}
	m, err := hhmm(set["dayStart"])
	if err != nil {
		return core.Calendar{}, err
	}
	return core.Calendar{Loc: loc, DayStart: m}, nil
}

// checkSettings: ajuste inválido derrubaria as rotas (ou o lembrete) depois de gravado.
func checkSettings(set map[string]string) error {
	if _, err := calendarOf(set); err != nil {
		return err
	}
	_, err := hhmm(set["remindAt"])
	return err
}

func hhmm(s string) (int, error) {
	var h, m int
	if _, err := fmt.Sscanf(s, "%d:%d", &h, &m); err != nil || h < 0 || h > 23 || m < 0 || m > 59 || len(s) != 5 {
		return 0, fmt.Errorf("horário inválido: %q", s)
	}
	return h*60 + m, nil
}

func (s *srv) getSettings(w http.ResponseWriter, r *http.Request) {
	set, err := s.settings()
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, set)
}

func (s *srv) putSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DayStart *string `json:"dayStart"`
		RemindAt *string `json:"remindAt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		badRequest(w, err.Error())
		return
	}
	set := map[string]string{}
	for key, v := range map[string]*string{"dayStart": body.DayStart, "remindAt": body.RemindAt} {
		if v == nil {
			continue
		}
		if _, err := hhmm(*v); err != nil {
			badRequest(w, err.Error())
			return
		}
		set[key] = *v
	}
	for key, v := range set {
		if err := db.SetSetting(s.DB, key, v); err != nil {
			fail(w, err)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *srv) today(w http.ResponseWriter, r *http.Request) {
	l, err := s.read()
	if err != nil {
		fail(w, err)
		return
	}
	day := l.cal.DayOf(s.Now())
	writeJSON(w, http.StatusOK, map[string]any{"day": day, "items": core.TodayList(l.Habits, core.Checks(l.Touches), day)})
}

// decodeDraft lê o rascunho do corpo e o normaliza; inválido responde 400.
func decodeDraft(w http.ResponseWriter, r *http.Request) (core.Draft, bool) {
	var d core.Draft
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		badRequest(w, err.Error())
		return d, false
	}
	d, err := d.Clean()
	if err != nil {
		badRequest(w, err.Error())
		return d, false
	}
	return d, true
}

// habit: o hábito do id, com o banco já lido; sem ele responde 404.
func (l loaded) habit(w http.ResponseWriter, id int) (core.Habit, bool) {
	for _, h := range l.Habits {
		if h.ID == id {
			return h, true
		}
	}
	http.Error(w, "hábito não encontrado", http.StatusNotFound)
	return core.Habit{}, false
}

func pathID(r *http.Request) int {
	id, _ := strconv.Atoi(r.PathValue("id"))
	return id
}

func (s *srv) createHabit(w http.ResponseWriter, r *http.Request) {
	d, ok := decodeDraft(w, r)
	if !ok {
		return
	}
	l, err := s.read()
	if err != nil {
		fail(w, err)
		return
	}
	id, err := db.SaveHabit(s.DB, d.New(l.cal.DayOf(s.Now())))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int{"id": id})
}

func (s *srv) updateHabit(w http.ResponseWriter, r *http.Request) {
	d, ok := decodeDraft(w, r)
	if !ok {
		return
	}
	l, err := s.read()
	if err != nil {
		fail(w, err)
		return
	}
	h, ok := l.habit(w, pathID(r))
	if !ok {
		return
	}
	if _, err := db.SaveHabit(s.DB, d.Apply(h, l.cal.DayOf(s.Now()))); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *srv) deleteHabit(w http.ResponseWriter, r *http.Request) {
	l, err := s.read()
	if err != nil {
		fail(w, err)
		return
	}
	h, ok := l.habit(w, pathID(r))
	if !ok {
		return
	}
	if err := db.DeleteHabit(s.DB, h.ID); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *srv) listHabits(w http.ResponseWriter, r *http.Request) {
	l, err := s.read()
	if err != nil {
		fail(w, err)
		return
	}
	checks := core.Checks(l.Touches)
	today := l.cal.DayOf(s.Now())
	type row struct {
		core.Habit
		Current core.Version `json:"current"`
		Streak  int          `json:"streak"`
	}
	out := []row{}
	for _, h := range l.Habits {
		out = append(out, row{h, h.Current(), core.HabitStats(h, checks, today, 1).Streak})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *srv) habitDetail(w http.ResponseWriter, r *http.Request) {
	l, err := s.read()
	if err != nil {
		fail(w, err)
		return
	}
	h, ok := l.habit(w, pathID(r))
	if !ok {
		return
	}
	today := l.cal.DayOf(s.Now())
	writeJSON(w, http.StatusOK, map[string]any{
		"habit": h, "current": h.Current(), "today": today,
		"stats": core.HabitStats(h, core.Checks(l.Touches), today, 12),
	})
}

func (s *srv) putCheck(w http.ResponseWriter, r *http.Request) {
	var b struct {
		HabitID int      `json:"habitId"`
		Day     core.Day `json:"day"`
		Done    bool     `json:"done"`
	}
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		badRequest(w, err.Error())
		return
	}
	if _, err := time.Parse("2006-01-02", b.Day); err != nil {
		badRequest(w, "dia inválido")
		return
	}
	l, err := s.read()
	if err != nil {
		fail(w, err)
		return
	}
	if b.Day > l.cal.DayOf(s.Now()) {
		badRequest(w, "dia no futuro")
		return
	}
	if _, ok := l.habit(w, b.HabitID); !ok {
		return
	}
	if err := db.AddCheck(s.DB, core.Touch{HabitID: b.HabitID, Day: b.Day, At: s.Now(), Done: b.Done}); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// reorder: os ids na ordem nova; hábito que não veio (arquivado, por
// exemplo) vai para o fim, na ordem em que estava.
func (s *srv) reorder(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs []int `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		badRequest(w, err.Error())
		return
	}
	l, err := s.read()
	if err != nil {
		fail(w, err)
		return
	}
	exists, seen := map[int]bool{}, map[int]bool{}
	for _, h := range l.Habits {
		exists[h.ID] = true
	}
	for _, id := range body.IDs {
		if !exists[id] || seen[id] {
			badRequest(w, fmt.Sprintf("hábito %d inválido ou repetido", id))
			return
		}
		seen[id] = true
	}
	ids := body.IDs
	for _, h := range l.Habits {
		if !seen[h.ID] {
			ids = append(ids, h.ID)
		}
	}
	if err := db.InTx(s.DB, func(tx *sql.Tx) error { return db.SetOrder(tx, ids) }); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
