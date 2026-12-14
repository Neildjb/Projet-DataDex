package handlers

import "net/http"

func Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		renderErreur(w, 404, "Page introuvable")
		return
	}

	render(w, "index.html", PageData{
		Titre: "Accueil",
	})
}

func About(w http.ResponseWriter, r *http.Request) {
	render(w, "about-us.html", PageData{
		Titre: "A propos",
	})
}
