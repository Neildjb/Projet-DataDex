package model

import "time"

type MatchSummary struct {
	MatchID         string    `json:"macthId"`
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
	MacthID  string `json:"matchId"`
	Champion string `json:"champion"`
	Mode     string `json:"mode"`
	Kills    int    `json:"kills"`
	Deaths   int    `json:"deaths"`
	Assists  int    `json:"assists"`
	Win      bool   `json:"win"`
	RiotID   string `json:"riotId"`
}
