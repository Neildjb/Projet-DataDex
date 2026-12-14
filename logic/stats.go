package logic

import (
	"sort"

	"DataDex/model"
)

// Les stats d'un champion : combien de parties, combien de victoires.
type ChampionStat struct {
	Nom       string
	Parties   int
	Victoires int
}

// WinRate renvoie le pourcentage de victoires sur ce champion.
func (c ChampionStat) WinRate() float64 {
	return float64(c.Victoires) / float64(c.Parties) * 100
}

// Les stats affichées en haut de la page profil.
type Stats struct {
	Parties   int
	Kills     float64 // moyenne par partie
	Deaths    float64 // moyenne par partie
	Assists   float64 // moyenne par partie
	KDA       float64
	Champions []ChampionStat // les 3 plus joués
}

// CalculerStats fait les moyennes K/D/A et le top 3 des champions.
func CalculerStats(liste []model.MatchSummary) Stats {
	stats := Stats{Parties: len(liste)}
	if len(liste) == 0 {
		return stats
	}

	kills := 0
	deaths := 0
	assists := 0
	var champions []ChampionStat

	for _, partie := range liste {
		kills += partie.Kills
		deaths += partie.Deaths
		assists += partie.Assists

		// On cherche si ce champion est déjà dans la liste
		trouve := false
		for i := range champions {
			if champions[i].Nom == partie.Champion {
				champions[i].Parties++
				if partie.Win {
					champions[i].Victoires++
				}
				trouve = true
			}
		}

		// Sinon on l'ajoute
		if !trouve {
			nouveau := ChampionStat{Nom: partie.Champion, Parties: 1}
			if partie.Win {
				nouveau.Victoires = 1
			}
			champions = append(champions, nouveau)
		}
	}

	nombre := float64(len(liste))
	stats.Kills = float64(kills) / nombre
	stats.Deaths = float64(deaths) / nombre
	stats.Assists = float64(assists) / nombre

	if deaths == 0 {
		stats.KDA = float64(kills + assists)
	} else {
		stats.KDA = float64(kills+assists) / float64(deaths)
	}

	// On trie : le champion le plus joué en premier
	sort.SliceStable(champions, func(i, j int) bool {
		return champions[i].Parties > champions[j].Parties
	})

	// On garde seulement les 3 premiers
	if len(champions) > 3 {
		champions = champions[:3]
	}
	stats.Champions = champions

	return stats
}
