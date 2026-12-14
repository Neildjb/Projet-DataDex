package handlers

import (
	"DataDex/api"
	"DataDex/logic"
	"DataDex/model"
	"DataDex/storage"
	"errors"
	"log"
	"net/http"
	"strconv"
)

const maxParties = 10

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
		code, message := codeDepuisErreur(err)
		renderErreur(w, code, message)
		return
	}
	summoner, err := api.GetSummoner(compte.PUUID)
	if err != nil {
		code, message := codeDepuisErreur(err)
		renderErreur(w, code, message)
		return
	}
	ligues, err := api.GetLeagueEntries(compte.PUUID)
	if err != nil {
		code, message := codeDepuisErreur(err)
		renderErreur(w, code, message)
		return
	}
	ids, err := api.GetMatchIDs(compte.PUUID, maxParties)
	if err != nil {
		code, message := codeDepuisErreur(err)
		renderErreur(w, code, message)
		return
	}
	var resumes []model.MatchSummary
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

	favorisListe, err := storage.Lister()
	if err != nil {
		log.Printf("erreur lors du chargement des favoris : %v", err)
		renderErreur(w, http.StatusInternalServerError, "Erreur interne")
		return
	}

	favoris := map[string]bool{}
	for _, f := range favorisListe {
		favoris[f.MatchID] = true
	}

	render(w, "profil.html", map[string]any{
		"Stats":    logic.CalculerStats(resumes),
		"Compte":   compte,
		"Summoner": summoner,
		"Ligues":   ligues,
		"Affiches": affiches,
		"Page":     page,
		"Criteres": criteres,
		"Favoris":  favoris,
	})
}
