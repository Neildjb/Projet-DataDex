package api

import (
	"DataDex/model"
	"fmt"
	"net/url"
	"strconv"
)

const regionalHost = "https://europe.api.riotgames.com"
const platformHost = "https://euw1.api.riotgames.com"

func GetAccount(nom, tag string) (model.Account, error) {
	endpoint := fmt.Sprintf(
		"%s/riot/account/v1/accounts/by-riot-id/%s/%s",
		regionalHost,
		url.PathEscape(nom),
		url.PathEscape(tag),
	)
	var account model.Account
	if err := get(endpoint, &account); err != nil {
		return model.Account{}, fmt.Errorf("obtenir le compte: %w", err)
	}
	return account, nil
}

func GetSummoner(puuid string) (model.Summoner, error) {
	endpoint := fmt.Sprintf(
		"%s/lol/summoner/v4/summoners/by-puuid/%s",
		platformHost,
		url.PathEscape(puuid),
	)
	var summoner model.Summoner
	if err := get(endpoint, &summoner); err != nil {
		return model.Summoner{}, fmt.Errorf("obtenir le summoner: %w", err)
	}
	return summoner, nil
}

func GetLeagueEntries(puuid string) ([]model.LeagueEntry, error) {
	endpoint := fmt.Sprintf(
		"%s/lol/league/v4/entries/by-puuid/%s",
		platformHost,
		url.PathEscape(puuid),
	)
	var entries []model.LeagueEntry
	if err := get(endpoint, &entries); err != nil {
		return nil, fmt.Errorf("obtenir les entrées de ligue: %w", err)
	}
	return entries, nil
}

func GetMatchIDs(puuid string, nombre int) ([]string, error) {
	if nombre < 0 || nombre > 100 {
		return nil, fmt.Errorf("nombre de matchs invalide: %d (attendu entre 0 et 100)", nombre)
	}

	query := url.Values{}
	query.Set("start", "0")
	query.Set("count", strconv.Itoa(nombre))
	endpoint := fmt.Sprintf(
		"%s/lol/match/v5/matches/by-puuid/%s/ids?%s",
		regionalHost,
		url.PathEscape(puuid),
		query.Encode(),
	)

	var matchIDs []string
	if err := get(endpoint, &matchIDs); err != nil {
		return nil, fmt.Errorf("obtenir les identifiants de matchs: %w", err)
	}
	return matchIDs, nil
}

func GetMatch(matchID string) (model.Match, error) {
	endpoint := fmt.Sprintf(
		"%s/lol/match/v5/matches/%s",
		regionalHost,
		url.PathEscape(matchID),
	)
	// Une partie terminée (garde en mémoire)
	if match, trouve := cacheLire(matchID); trouve {
		return match, nil
	}
	var match model.Match
	if err := get(endpoint, &match); err != nil {
		return model.Match{}, fmt.Errorf("obtenir le match: %w", err)
	}
	cacheEcrire(matchID, match)
	return match, nil
}
