<<<<<<< HEAD
package logic
=======
package logic

import (
	"strings"

	"DataDex/model"
)

type Criteres struct {
	Q        string
	Resultat string
	Position string
	Mode     string
}

func Filtrer(liste []model.MatchSummary, c Criteres) []model.MatchSummary {
	q := strings.ToLower(strings.TrimSpace(c.Q))
	resultat := make([]model.MatchSummary, 0, len(liste))

	for _, match := range liste {
		if q != "" &&
			!strings.Contains(strings.ToLower(match.Champion), q) &&
			!strings.Contains(strings.ToLower(match.Mode), q) {
			continue
		}

		if c.Resultat == "win" && !match.Win {
			continue
		}
		if c.Resultat == "loss" && match.Win {
			continue
		}
		if c.Position != "" && match.Position != c.Position {
			continue
		}
		if c.Mode != "" && match.Mode != c.Mode {
			continue
		}

		resultat = append(resultat, match)
	}

	return resultat
}
>>>>>>> handlers
