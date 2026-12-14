package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"DataDex/handlers"
)

func main() {
	if os.Getenv("RIOT_API_KEY") == "" {
		log.Println("Erreur : la variable RIOT_API_KEY doit être définie.")
		os.Exit(1)
	}

	if err := handlers.InitTemplates(); err != nil {
		log.Fatalf("Impossible de charger les templates : %v", err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", handlers.Home)
	mux.HandleFunc("GET /search", handlers.Search)
	mux.HandleFunc("GET /player/{nom}/{tag}", handlers.Player)
	mux.HandleFunc("GET /match/{id}", handlers.MatchDetail)
	mux.HandleFunc("GET /favorites", handlers.FavoritesPage)
	mux.HandleFunc("POST /favorites/add", handlers.FavoriteAdd)
	mux.HandleFunc("POST /favorites/remove", handlers.FavoriteRemove)
	mux.HandleFunc("GET /about", handlers.About)
	mux.Handle("GET /static/", http.StripPrefix(
		"/static/",
		http.FileServer(http.Dir("static")),
	))
	mux.HandleFunc("/", handlers.NotFound)

	serveur := &http.Server{
		Addr:              ":8080",
		Handler:           handlers.Recover(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
	}

	log.Println("Serveur lancé sur http://localhost:8080")
	if err := serveur.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("Erreur au démarrage du serveur : %v", err)
	}
}
