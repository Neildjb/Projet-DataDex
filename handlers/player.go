package handlers

import (
	"DataDex/api"
	"errors"
	"net/http"
	"strconv"
)

func Player(w http.ResponseWriter, r *http.Request) {
	nom := r.PathValue("nom")
	tag := r.PathValue("tag")
	q := r.URL.Query()

	criteres := logic.Criteres{
		Q:        q.Get("q"),
		Resultat: q.Get("result"),
		Position: q.Get("position"),
		Mode:     q.Get("mode"),
	}

	taille, err := strconv.Atoi(q.Get("size"))
	if err != nil {
		taille = 0
	}
	numero, err := strconv.Atoi(q.Get("page"))
	if err != nil {
		numero = 1
	}
	compte, err := api.GetAccount(nom, tag)
	if err != nil {
		renderErreur(w, err)
		return
	}
	summoner, err := api.GetSummoner(compte.PUUID)
	if err != nil {
		renderErreur(w, err)
		return
	}
	ligues, err := api.GetLeagueEntries(compte.PUUID)
	if err != nil {
		renderErreur(w, err)
		return
	}
	ids, err := api.GetMatchIDs(compte.PUUID, MAX_PARTIES)
	if err != nil {
		renderErreur(w, err)
		return
	}
	var resumes []logic.Summary
boucle:
	for _, id := range ids {
		match, err := api.GetMatch(id)
		if err != nil {
			if errors.Is(err, api.ErrTropDeRequetes) {
				break boucle
			}
			continue
		}
		resume, ok := logic.BuildSummary(match, compte.PUUID)
		if ok {
			resumes = append(resumes, resume)
		}
	}

	filtres := logic.Filtrer(resumes, criteres)
	page := logic.Paginer(len(filtres), numero, taille)
	affiches := filtres[page.Debut:page.Fin]

	favoris := map[string]bool{}
	for _, f := range storage.Lister() {
		favoris[f.MatchID] = true
	}

	render(w, "player.html", map[string]any{
		"Compte":   compte,
		"Summoner": summoner,
		"Ligues":   ligues,
		"Affiches": affiches,
		"Page":     page,
		"Criteres": criteres,
		"Favoris":  favoris,
	})
}
