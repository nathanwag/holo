package server

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestLembretePadraoAs22EConfiguravel(t *testing.T) {
	a := newApp(t, "2026-12-16 09:00")
	var set map[string]string
	a.do("GET", "/api/settings", nil, &set)
	if set["remindAt"] != "22:00" {
		t.Fatalf("remindAt padrão = %q", set["remindAt"])
	}
	if code := a.do("PUT", "/api/settings", map[string]any{"remindAt": "21:30"}, nil); code != 204 {
		t.Fatalf("PUT = %d", code)
	}
	a.do("GET", "/api/settings", nil, &set)
	if set["remindAt"] != "21:30" {
		t.Fatalf("remindAt = %q", set["remindAt"])
	}
	if code := a.do("PUT", "/api/settings", map[string]any{"remindAt": "24:00"}, nil); code != 400 {
		t.Fatalf("horário inválido = %d", code)
	}
}

// phone faz o papel do serviço de push do aparelho: guarda a chave da
// inscrição e decifra (RFC 8291) o que o servidor manda.
type phone struct {
	t      *testing.T
	srv    *httptest.Server
	key    *ecdh.PrivateKey
	auth   []byte
	status int
	mu     sync.Mutex
	got    []map[string]string
}

func newPhone(t *testing.T) *phone {
	p := &phone{t: t, status: 201, auth: make([]byte, 16)}
	rand.Read(p.auth)
	p.key, _ = ecdh.P256().GenerateKey(rand.Reader)
	p.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "vapid t=") {
			t.Errorf("sem VAPID: %q", r.Header.Get("Authorization"))
		}
		body, _ := io.ReadAll(r.Body)
		p.mu.Lock()
		p.got = append(p.got, p.decrypt(body))
		p.mu.Unlock()
		w.WriteHeader(p.status)
	}))
	t.Cleanup(p.srv.Close)
	return p
}

func (p *phone) subscription() map[string]any {
	b64 := base64.RawURLEncoding.EncodeToString
	return map[string]any{"endpoint": p.srv.URL + "/push/abc", "keys": map[string]string{
		"p256dh": b64(p.key.PublicKey().Bytes()), "auth": b64(p.auth)}}
}

func (p *phone) decrypt(body []byte) map[string]string {
	salt, idlen := body[:16], int(body[20])
	server, err := ecdh.P256().NewPublicKey(body[21 : 21+idlen])
	if err != nil {
		p.t.Fatal(err)
	}
	shared, _ := p.key.ECDH(server)
	info := append(append([]byte("WebPush: info\x00"), p.key.PublicKey().Bytes()...), server.Bytes()...)
	ikm, _ := hkdf.Key(sha256.New, shared, p.auth, string(info), 32)
	cek, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	nonce, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	block, _ := aes.NewCipher(cek)
	gcm, _ := cipher.NewGCM(block)
	plain, err := gcm.Open(nil, nonce, body[21+idlen:], nil)
	if err != nil {
		p.t.Fatal(err)
	}
	plain = plain[:strings.LastIndexByte(string(plain), 2)]
	var msg map[string]string
	if err := json.Unmarshal(plain, &msg); err != nil {
		p.t.Fatalf("mensagem %q: %v", plain, err)
	}
	return msg
}

func (p *phone) count() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.got)
}

func (a *app) remind() {
	a.t.Helper()
	if err := a.h.Remind(); err != nil {
		a.t.Fatal(err)
	}
}

func TestLembreteChegaUmaVezNoHorarioComOQueFalta(t *testing.T) {
	a := newApp(t, "2026-12-16 21:59")
	p := newPhone(t)
	var key struct{ Key string }
	a.do("GET", "/api/push", nil, &key)
	if len(key.Key) < 80 {
		t.Fatalf("chave pública = %q", key.Key)
	}
	if code := a.do("POST", "/api/push", p.subscription(), nil); code != 204 {
		t.Fatalf("inscrever = %d", code)
	}
	var h struct{ ID int }
	a.do("POST", "/api/habits", map[string]any{"name": "Ler", "schedule": map[string]any{"kind": "daily"}}, &h)
	a.do("POST", "/api/habits", map[string]any{"name": "Correr", "schedule": map[string]any{"kind": "daily"}}, nil)

	a.remind()
	if p.count() != 0 {
		t.Fatal("mandou antes das 22:00")
	}
	a.setNow("2026-12-16 22:00")
	a.remind()
	a.setNow("2026-12-16 22:30")
	a.remind()
	if p.count() != 1 {
		t.Fatalf("às 22h: %d notificações, quer 1", p.count())
	}
	if got := p.got[0]; got["title"] != "Holo" || got["body"] != "Faltam 2 diários hoje." {
		t.Fatalf("mensagem = %v", got)
	}

	a.setNow("2026-12-17 22:01")
	a.do("PUT", "/api/checks", map[string]any{"habitId": h.ID, "day": "2026-12-17", "done": true}, nil)
	a.remind()
	if p.count() != 2 || p.got[1]["body"] != "Falta 1 diário hoje." {
		t.Fatalf("dia seguinte: %v", p.got)
	}
}

func TestLembretePerdidoNaoSaiAtrasado(t *testing.T) {
	a := newApp(t, "2026-12-16 23:05") // servidor voltou depois da janela
	p := newPhone(t)
	a.do("POST", "/api/push", p.subscription(), nil)
	a.remind()
	a.do("PUT", "/api/settings", map[string]any{"remindAt": "08:00"}, nil)
	a.remind()
	if p.count() != 0 {
		t.Fatalf("%d notificações fora do horário", p.count())
	}
	a.do("PUT", "/api/settings", map[string]any{"remindAt": "23:00"}, nil)
	a.remind()
	if p.count() != 1 || p.got[0]["body"] != "Hora de marcar os hábitos de hoje." {
		t.Fatalf("dentro da janela: %v", p.got)
	}
}

func TestInscricaoExpiradaOuDesfeitaParaDeReceber(t *testing.T) {
	a := newApp(t, "2026-12-16 22:00")
	gone, off := newPhone(t), newPhone(t)
	gone.status = http.StatusGone
	a.do("POST", "/api/push", gone.subscription(), nil)
	a.do("POST", "/api/push", off.subscription(), nil)
	var sent struct{ Sent int }
	a.do("POST", "/api/push/test", nil, &sent)
	if sent.Sent != 1 || gone.count() != 1 || off.count() != 1 {
		t.Fatalf("teste: sent=%d gone=%d off=%d", sent.Sent, gone.count(), off.count())
	}
	a.do("DELETE", "/api/push", map[string]any{"endpoint": off.subscription()["endpoint"]}, nil)
	a.remind()
	if gone.count() != 1 || off.count() != 1 {
		t.Fatalf("depois: gone=%d off=%d", gone.count(), off.count())
	}
}
