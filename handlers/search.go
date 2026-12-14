package handlers

import (
	"net/http"
	"net/url"
	"strings"

	"DataDex/api"
)

func Search(w http.ResponseWriter, r *http.Request) {
	riotID := strings.TrimSpace(r.URL.Query().Get("riotid"))
	if riotID == "" {
		renderErreur(w, http.StatusBadRequest, "Saisis un Riot ID (Nom#Tag)")
		return
	}

	separateur := strings.LastIndex(riotID, "#")
	if separateur <= 0 || separateur == len(riotID)-1 {
		renderErreur(w, http.StatusBadRequest, "Format attendu : Nom#Tag")
		return
	}

	nom := riotID[:separateur]
	tag := riotID[separateur+1:]

	afficherErreurAPI := func(err error) {
		code, message := codeDepuisErreur(err)
		renderErreur(w, code, message)
	}

	compte, err := api.GetAccount(nom, tag)
	if err != nil {
		afficherErreurAPI(err)
		return
	}

	lienJoueur := "/player/" + url.PathEscape(compte.GameName) + "/" + url.PathEscape(compte.TagLine)
	http.Redirect(w, r, lienJoueur, http.StatusSeeOther)
}
