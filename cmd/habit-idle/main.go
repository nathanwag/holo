package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"habit-idle/internal/db"
	"habit-idle/internal/server"
	"habit-idle/web"
	_ "time/tzdata"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "catalog" {
		if err := catalog(); err != nil {
			log.Fatal(err)
		}
		return
	}
	d, err := db.Open(db.DefaultPath())
	if err != nil {
		log.Fatal(err)
	}
	defer d.Close()
	if len(os.Args) > 2 && os.Args[1] == "backup" {
		b, err := server.Export(d)
		if err != nil {
			log.Fatal(err)
		}
		out, _ := json.MarshalIndent(b, "", " ")
		if err := os.WriteFile(os.Args[2], out, 0o644); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "demo" {
		if err := demo(d, time.Now()); err != nil {
			log.Fatal(err)
		}
		return
	}
	addr := env("HOST", "127.0.0.1") + ":" + env("PORT", "3002")
	log.Printf("habit-idle em http://%s", addr)
	srv := server.New(server.Deps{DB: d, Web: web.FS, Images: filepath.Join(filepath.Dir(db.DefaultPath()), "cards")})
	go func() {
		for range time.Tick(30 * time.Second) {
			if err := srv.Remind(); err != nil {
				log.Printf("lembrete: %v", err)
			}
		}
	}()
	log.Fatal(http.ListenAndServe(addr, srv))
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
