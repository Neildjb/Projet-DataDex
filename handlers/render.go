package handlers

import (
	"DataDex/api"
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
)

var templates *template.Template

type PageData struct {
	Titre   string
	Donnees any
	Erreur  string
}

func InitTemplates() error {
	fonctions := template.FuncMap{
		"iconeChampion": api.IconeChampionURL,
		"iconeItem":     api.IconeItemURL,
		"iconeProfil":   api.IconeProfilURL,
		"add":           func(a, b int) int { return a + b },
		"sub":           func(a, b int) int { return a - b },
		"pourcent":      func(x float64) string { return fmt.Sprintf("%.1f", x) },
	}

	var err error
	templates, err = template.New("").Funcs(fonctions).ParseGlob("templates/*.html")
	return err
}

func render(w http.ResponseWriter, nomTemplate string, data any) {
	var buffer bytes.Buffer

	if err := templates.ExecuteTemplate(&buffer, nomTemplate, data); err != nil {
		log.Println("erreur template", nomTemplate, ":", err)
		renderErreur(w, http.StatusInternalServerError, "Erreur interne")
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(buffer.Bytes())
}

func renderErreur(w http.ResponseWriter, codeHTTP int, message string) {
	data := struct {
		Code    int
		Message string
	}{
		Code:    codeHTTP,
		Message: message,
	}

	var buffer bytes.Buffer
	if err := templates.ExecuteTemplate(&buffer, "error.html", data); err != nil {
		log.Println("erreur template error.html :", err)
		http.Error(w, "Erreur interne", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(codeHTTP)
	_, _ = w.Write(buffer.Bytes())
}

func NotFound(w http.ResponseWriter, _ *http.Request) {
	renderErreur(w, http.StatusNotFound, "Page introuvable")
}

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recuperation := recover(); recuperation != nil {
				log.Printf("panic récupéré : %v", recuperation)
				renderErreur(w, http.StatusInternalServerError, "Erreur interne")
			}
		}()

		next.ServeHTTP(w, r)
	})
}

func codeDepuisErreur(err error) (int, string) {
	switch {
	case errors.Is(err, api.ErrIntrouvable):
		return http.StatusNotFound, "Joueur ou partie introuvable"
	case errors.Is(err, api.ErrCle):
		return http.StatusInternalServerError, "Problème de configuration du serveur"
	case errors.Is(err, api.ErrTropDeRequetes):
		return http.StatusTooManyRequests, "Trop de requêtes, réessaie dans un instant"
	case errors.Is(err, api.ErrServiceHS):
		return http.StatusServiceUnavailable, "Le service Riot est indisponible"
	default:
		return http.StatusInternalServerError, "Erreur interne"
	}
}
