package handlers

import (
	"net/http"

	"DataDex/api"
	"DataDex/model"
)

func MatchDetail(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	puuid := r.URL.Query().Get("puuid")

	match, err := api.GetMatch(id)
	if err != nil {
		code, message := codeDepuisErreur(err)
		renderErreur(w, code, message)
		return
	}

	var equipeGagnante []model.Participant
	var equipePerdante []model.Participant

	for _, participant := range match.Info.Participants {
		if participant.Win {
			equipeGagnante = append(equipeGagnante, participant)
		} else {
			equipePerdante = append(equipePerdante, participant)
		}
	}

	estFavori := false

	render(w, "match.html", map[string]any{
		"Match":          match,
		"EquipeGagnante": equipeGagnante,
		"EquipePerdante": equipePerdante,
		"PUUID":          puuid,
		"EstFavori":      estFavori,
	})
}
