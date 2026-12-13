package api

import (
	"DataDex/model"
	"sync"
)

var (
	matchCache = make(map[string]model.Match)
	verrou     sync.RWMutex
)

func cacheLire(matchID string) (model.Match, bool) {
	verrou.RLock()
	defer verrou.RUnlock()

	match, trouve := matchCache[matchID]
	return match, trouve
}
func cacheEcrire(matchID string, match model.Match) {
	verrou.Lock()
	defer verrou.Unlock()

	matchCache[matchID] = match
}
