package model

import (
	"fmt"
	"time"
)

type MatchSummary struct {
	MatchID         string    `json:"matchId"`
	Champion        string    `json:"champion"`
	Position        string    `json:"position"`
	Mode            string    `json:"mode"`
	Kills           int       `json:"kills"`
	Deaths          int       `json:"deaths"`
	Assists         int       `json:"assists"`
	CS              int       `json:"cs"`
	Win             bool      `json:"win"`
	DurationSeconds int64     `json:"durationSeconds"`
	Date            time.Time `json:"date"`
	Items           []int     `json:"items"`
}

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

// KDA renvoie (kills + assists) / deaths pour une partie.
func (m MatchSummary) KDA() float64 {
	if m.Deaths == 0 {
		return float64(m.Kills + m.Assists)
	}
	return float64(m.Kills+m.Assists) / float64(m.Deaths)
}

// Duree renvoie la durée au format "32:05".
func (m MatchSummary) Duree() string {
	return fmt.Sprintf("%d:%02d", m.DurationSeconds/60, m.DurationSeconds%60)
}
