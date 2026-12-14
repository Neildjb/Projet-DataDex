package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

const chemin = "data/favorites.json"

var verrou sync.Mutex

type Favorite struct {
	MatchID  string `json:"matchId"`
	Champion string `json:"champion"`
	Mode     string `json:"mode"`
	Kills    int    `json:"kills"`
	Deaths   int    `json:"deaths"`
	Assists  int    `json:"assists"`
	Win      bool   `json:"win"`
	RiotID   string `json:"riotId"`
}

func charger() ([]Favorite, error) {
	donnees, err := os.ReadFile(chemin)
	if os.IsNotExist(err) {
		return []Favorite{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("lire les favoris : %w", err)
	}

	var favoris []Favorite
	if err := json.Unmarshal(donnees, &favoris); err != nil {
		return nil, fmt.Errorf("décoder les favoris : %w", err)
	}

	return favoris, nil
}
func sauver(favoris []Favorite) error {
	dossier := filepath.Dir(chemin)
	if err := os.MkdirAll(dossier, 0755); err != nil {
		return fmt.Errorf("créer le dossier des favoris : %w", err)
	}

	fichierTemp, err := os.CreateTemp(dossier, "favorites-*.tmp")
	if err != nil {
		return fmt.Errorf("créer le fichier temporaire : %w", err)
	}
	defer os.Remove(fichierTemp.Name())

	encodeur := json.NewEncoder(fichierTemp)
	encodeur.SetIndent("", "  ")
	if err := encodeur.Encode(favoris); err != nil {
		fichierTemp.Close()
		return fmt.Errorf("encoder les favoris : %w", err)
	}

	if err := fichierTemp.Close(); err != nil {
		return fmt.Errorf("fermer le fichier temporaire : %w", err)
	}

	if err := os.Rename(fichierTemp.Name(), chemin); err != nil {
		return fmt.Errorf("remplacer le fichier des favoris : %w", err)
	}

	return nil
}

func Lister() ([]Favorite, error) {
	verrou.Lock()
	defer verrou.Unlock()

	return charger()
}

func Ajouter(f Favorite) error {
	verrou.Lock()
	defer verrou.Unlock()

	favoris, err := charger()
	if err != nil {
		return err
	}

	for _, favori := range favoris {
		if favori.MatchID == f.MatchID {
			return nil
		}
	}

	favoris = append(favoris, f)
	return sauver(favoris)
}

func Supprimer(matchID string) error {
	verrou.Lock()
	defer verrou.Unlock()

	favoris, err := charger()
	if err != nil {
		return err
	}

	resultat := make([]Favorite, 0, len(favoris))
	for _, favori := range favoris {
		if favori.MatchID != matchID {
			resultat = append(resultat, favori)
		}
	}

	return sauver(resultat)
}

func EstFavori(matchID string) (bool, error) {
	favoris, err := Lister()
	if err != nil {
		return false, err
	}

	for _, favori := range favoris {
		if favori.MatchID == matchID {
			return true, nil
		}
	}

	return false, nil
}
