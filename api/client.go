package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"
)

var (
	ErrServiceHS      = errors.New("service Riot indisponible")
	ErrIntrouvable    = errors.New("ressource introuvable")
	ErrCle            = errors.New("clé Riot invalide ou absente")
	ErrTropDeRequetes = errors.New("trop de requêtes")
)

func get(url string, result interface{}) error {
	key := os.Getenv("RIOT_API_KEY")
	if key == "" {
		return fmt.Errorf("%w: variable RIOT_API_KEY absente", ErrCle)
	}

	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("préparer la requête GET: %w", err)
	}
	request.Header.Set("X-Riot-Token", key)

	client := &http.Client{Timeout: 10 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrServiceHS, err)
	}
	defer response.Body.Close()

	switch response.StatusCode {
	case http.StatusOK:
		if err := json.NewDecoder(response.Body).Decode(result); err != nil {
			return fmt.Errorf("décoder la réponse JSON: %w", err)
		}
		return nil
	case http.StatusNotFound:
		return ErrIntrouvable
	case http.StatusUnauthorized, http.StatusForbidden:
		return ErrCle
	case http.StatusTooManyRequests:
		return ErrTropDeRequetes
	default:
		return fmt.Errorf("réponse HTTP inattendue: %d", response.StatusCode)
	}
}
