package api

import (
	"fmt"
	"net/url"
	"strconv"
	"sync"
)

const versionParDefaut = "16.24.1"

var (
	versionCache string
	versionMu    sync.RWMutex
)

func Version() string {
	versionMu.RLock()
	version := versionCache
	versionMu.RUnlock()

	if version != "" {
		return version
	}

	var versions []string
	if err := get(
		"https://ddragon.leagueoflegends.com/api/versions.json",
		&versions,
	); err != nil || len(versions) == 0 {
		return versionParDefaut
	}

	versionMu.Lock()
	if versionCache == "" {
		versionCache = versions[0]
	}
	version = versionCache
	versionMu.Unlock()

	return version
}

func IconeProfilURL(id int) string {
	return fmt.Sprintf(
		"https://ddragon.leagueoflegends.com/cdn/%s/img/profileicon/%s.png",
		Version(),
		strconv.Itoa(id),
	)
}

func IconeChampionURL(nom string) string {
	return fmt.Sprintf(
		"https://ddragon.leagueoflegends.com/cdn/%s/img/champion/%s.png",
		Version(),
		url.PathEscape(nom),
	)
}

func IconeItemURL(id int) string {
	return fmt.Sprintf(
		"https://ddragon.leagueoflegends.com/cdn/%s/img/item/%s.png",
		Version(),
		strconv.Itoa(id),
	)
}
