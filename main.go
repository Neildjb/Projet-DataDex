package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"DataDex/handlers"
)

// chargerEnv lit le fichier .env (lignes "NOM=valeur") et met chaque valeur
// dans les variables d'environnement. S'il n'y a pas de .env, on ne fait rien.
func chargerEnv() {
	contenu, err := os.ReadFile(".env")
	if err != nil {
		return
	}

	for _, ligne := range strings.Split(string(contenu), "\n") {
		ligne = strings.TrimSpace(ligne)
		nom, valeur, trouve := strings.Cut(ligne, "=")
		if !trouve || strings.HasPrefix(ligne, "#") {
			continue // ligne vide, commentaire ou sans "="
		}
		valeur = strings.Trim(strings.TrimSpace(valeur), `"`) // enlève les guillemets
		os.Setenv(strings.TrimSpace(nom), valeur)
	}
}

func main() {
	chargerEnv()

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
	//mux.HandleFunc("GET /favorites", handlers.FavoritesPage)
	//mux.HandleFunc("POST /favorites/add", handlers.FavoriteAdd)
	//mux.HandleFunc("POST /favorites/remove", handlers.FavoriteRemove)
	mux.HandleFunc("GET /about", handlers.About)
	mux.Handle("GET /css/", http.StripPrefix("/css/", http.FileServer(http.Dir("css"))))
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