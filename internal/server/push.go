package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/SherClockHolmes/webpush-go"

	"habit-idle/internal/core"
	"habit-idle/internal/db"
)

// Fora disso o lembrete perdido (servidor fora do ar, horário trocado para
// antes de agora) não sai atrasado.
const remindWindow = time.Hour

// keys: o par VAPID, criado no primeiro uso.
func (s *srv) keys() (public, private, sent string, err error) {
	public, private, sent, ok, err := db.PushKeys(s.DB)
	if err != nil || ok {
		return public, private, sent, err
	}
	priv, pub, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		return "", "", "", err
	}
	if err := db.SavePushKeys(s.DB, pub, priv); err != nil {
		return "", "", "", err
	}
	public, private, sent, _, err = db.PushKeys(s.DB)
	return public, private, sent, err
}

func (s *srv) pushKey(w http.ResponseWriter, r *http.Request) {
	public, _, _, err := s.keys()
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"key": public})
}

func (s *srv) subscribe(w http.ResponseWriter, r *http.Request) {
	var sub db.PushSub
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil || sub.Endpoint == "" || sub.Keys.P256dh == "" || sub.Keys.Auth == "" {
		badRequest(w, "inscrição inválida")
		return
	}
	if err := db.SavePushSub(s.DB, sub); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *srv) unsubscribe(w http.ResponseWriter, r *http.Request) {
	var sub db.PushSub
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		badRequest(w, err.Error())
		return
	}
	if err := db.DeletePushSub(s.DB, sub.Endpoint); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// pushTest manda o lembrete agora, para conferir que chega.
func (s *srv) pushTest(w http.ResponseWriter, r *http.Request) {
	l, err := s.read()
	if err != nil {
		fail(w, err)
		return
	}
	n, err := s.send(reminder(l, s.Now()))
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"sent": n})
}

// Remind manda o lembrete do dia se chegou a hora e ele ainda não saiu.
// main chama a cada meio minuto.
func (s *srv) Remind() error {
	l, err := s.read()
	if err != nil {
		return err
	}
	_, _, sent, err := s.keys()
	if err != nil {
		return err
	}
	at, _ := hhmm(l.set["remindAt"])
	last, _ := time.Parse(time.RFC3339, sent)
	now := s.Now()
	due, ok := dueReminder(now.In(l.cal.Loc), at, last)
	if !ok {
		return nil
	}
	if err := db.SetPushSent(s.DB, due.Format(time.RFC3339)); err != nil {
		return err
	}
	_, err = s.send(reminder(l, now))
	return err
}

// dueReminder: o horário de lembrete (hoje ou ontem, no fuso de now) que já
// chegou, ainda está na janela e é posterior ao último enviado.
func dueReminder(now time.Time, at int, last time.Time) (time.Time, bool) {
	for back := 0; back <= 1; back++ {
		d := now.AddDate(0, 0, -back)
		t := time.Date(d.Year(), d.Month(), d.Day(), at/60, at%60, 0, 0, now.Location())
		if !now.Before(t) && now.Sub(t) < remindWindow && t.After(last) {
			return t, true
		}
	}
	return time.Time{}, false
}

func reminder(l loaded, now time.Time) map[string]string {
	missions, left := 0, 0
	for _, it := range core.TodayList(l.Habits, core.Checks(l.Touches), l.cal.DayOf(now)) {
		if it.Mission() {
			missions++
			if !it.Done {
				left++
			}
		}
	}
	body := "Hora de marcar os hábitos de hoje."
	switch {
	case left == 1:
		body = "Falta 1 diário hoje."
	case left > 1:
		body = fmt.Sprintf("Faltam %d diários hoje.", left)
	case missions > 0:
		body = "Dia fechado: todos os diários marcados."
	}
	return map[string]string{"title": "Holo", "body": body}
}

// send manda msg a todos os aparelhos inscritos; inscrição que o serviço de
// push diz que acabou (404/410) sai. Devolve quantos aceitaram.
func (s *srv) send(msg map[string]string) (int, error) {
	public, private, _, err := s.keys()
	if err != nil {
		return 0, err
	}
	subs, err := db.PushSubs(s.DB)
	if err != nil {
		return 0, err
	}
	payload, _ := json.Marshal(msg)
	n := 0
	for _, sub := range subs {
		res, err := webpush.SendNotification(payload, &webpush.Subscription{
			Endpoint: sub.Endpoint, Keys: webpush.Keys{P256dh: sub.Keys.P256dh, Auth: sub.Keys.Auth},
		}, &webpush.Options{
			HTTPClient: s.Fetch, TTL: int(remindWindow.Seconds()), Topic: "lembrete",
			// A Apple recusa o JWT sem um sub https: ou mailto: de verdade.
			Subscriber:      "https://github.com/nathanwag/holo",
			VAPIDPublicKey:  public,
			VAPIDPrivateKey: private,
		})
		if err != nil {
			log.Printf("push: %v", err)
			continue
		}
		res.Body.Close()
		switch {
		case res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone:
			if err := db.DeletePushSub(s.DB, sub.Endpoint); err != nil {
				return n, err
			}
		case res.StatusCode >= 300:
			log.Printf("push: %s respondeu %d", sub.Endpoint, res.StatusCode)
		default:
			n++
		}
	}
	return n, nil
}
