package main

import (
	"crypto/tls"
	"log"
	"net/http"
	"os"

	"golang.org/x/crypto/acme/autocert"

	"video-chat/handlers"
	"video-chat/room"
)

func main() {
	manager := room.NewManager()
	wsHandler := handlers.NewWebSocketHandler(manager)

	// CORS middleware
	corsMiddleware := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next(w, r)
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", wsHandler.HandleConnection)
	mux.HandleFunc("/api/rooms", corsMiddleware(wsHandler.HandleCreateRoom))

	// Serve static files with SPA fallback
	staticDir := os.Getenv("STATIC_DIR")
	if staticDir == "" {
		staticDir = "./static"
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Try to serve the file directly
		path := staticDir + r.URL.Path
		if r.URL.Path == "/" {
			path = staticDir + "/index.html"
		}

		// Check if file exists
		if _, err := os.Stat(path); os.IsNotExist(err) {
			// SPA fallback - serve index.html for client-side routing
			http.ServeFile(w, r, staticDir+"/index.html")
			return
		}

		http.ServeFile(w, r, path)
	})

	// Check if running in production (HTTPS) or development (HTTP)
	if os.Getenv("ENABLE_HTTPS") == "true" {
		certManager := autocert.Manager{
			Prompt:     autocert.AcceptTOS,
			HostPolicy: autocert.HostWhitelist("video.localrivet.com"),
			Cache:      autocert.DirCache("/var/lib/autocert"),
		}

		server := &http.Server{
			Addr:    ":443",
			Handler: mux,
			TLSConfig: &tls.Config{
				GetCertificate: certManager.GetCertificate,
				MinVersion:     tls.VersionTLS12,
			},
		}

		// HTTP server for ACME challenges and redirect to HTTPS
		go func() {
			log.Println("Starting HTTP server on :80 for ACME challenges")
			h := certManager.HTTPHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, "https://"+r.Host+r.URL.String(), http.StatusMovedPermanently)
			}))
			if err := http.ListenAndServe(":80", h); err != nil {
				log.Printf("HTTP server error: %v", err)
			}
		}()

		log.Println("Starting HTTPS server on :443 for video.localrivet.com")
		if err := server.ListenAndServeTLS("", ""); err != nil {
			log.Fatal(err)
		}
	} else {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		log.Printf("Starting HTTP server on :%s (development mode)", port)
		if err := http.ListenAndServe(":"+port, mux); err != nil {
			log.Fatal(err)
		}
	}
}
