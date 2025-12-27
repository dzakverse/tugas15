package main

import (
	"log"
	"net/http"
	"os"
	"time"
)

func handlerIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("Welcome"))
}

func handlerHello(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(`
    <!DOCTYPE html>
    <html>
    <head>
        <title>Proyek Komputasi Awan</title>
        <style>
            body {
                background-color: #121212;
                color: #ffffff;
                font-family: Arial, sans-serif;
                text-align: center;
                padding-top: 50px;
            }
            h1 { color: #00ffcc; }
            ul { list-style: none; padding: 0; }
            li { margin: 5px 0; }
            .footer { margin-top: 40px; font-size: 0.9em; color: #aaaaaa; }
        </style>
    </head>
    <body>
        <h1>Hello World!</h1>
        <h2>KOMPUTASI AWAN DAN TERDISTRIBUSI - Working with Clouds</h2>
        <p>Kelompok: 8</p>
        <h3>Anggota:</h3>
        <ul>
            <li>Dzaki Resalianto</li>
            <li>Andhika Haqqa Syahrony</li>
            <li>Fadhel Setiawan</li>
        </ul>
        <div class="footer">&copy; 2025 Telkom University</div>
    </body>
    </html>
    `))
}

// Liveness/health check
func handlerHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"ok","ts":"` + time.Now().UTC().Format(time.RFC3339) + `"}`))
}

func main() {
	http.HandleFunc("/", handlerIndex)
	http.HandleFunc("/index", handlerIndex)
	http.HandleFunc("/hello", handlerHello)
	http.HandleFunc("/healthz", handlerHealth)

	addr := ":" + getEnv("PORT", "80")
	log.Printf("server started at %s", addr)

	// Tunable timeouts for reliability
	srv := &http.Server{
		Addr:         addr,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func getEnv(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}
