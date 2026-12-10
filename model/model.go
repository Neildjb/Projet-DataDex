package model

type Account struct {
	PUUID    string `json:"puuid"`
	GameName string `json:"gameName"`
	TagLine  string `json:"tagLine"`
}
type Summoner struct {
	PUUID         string `json:"puuid"`
	ProfileIconID int    `json:"profileIconId"`
	SummonerLevel int    `json:"summonerLevel"`
}
type LeagueEntry struct {
	QueueType    string `json:"queueType"`
	Tier         string `json:"tier"`
	Rank         string `json:"rank"`
	LeaguePoints int    `json:"leaguePoints"`
	Wins         int    `json:"wins"`
	Losses       int    `json:"losses"`
}

func (e LeagueEntry) WinRate() float64 {
	total := e.Wins + e.Losses
	if total == 0 {
		return 0
	}
	return float64(e.Wins) / float64(total) * 100
}

type Match struct {
	Metadata Metadata `json:"metadata"`
	Info     Info     `json:"info"`
}
type Metadata struct {
	MatchID      string   `json:"matchId"`
	Participants []string `json:"participants"`
}
type Info struct {
	GameDuration int64         `json:"gameDuration"`
	GameMode     string        `json:"gameMode"`
	QueueID      int           `json:"queueId"`
	GameCreation int64         `json:"gameCreation"`
	Participants []Participant `json:"participants"`
}
type Participant struct {
	PUUID                string `json:"puuid"`
	RiotIDName           string `json:"riotIdName"`
	RiotIDTagLine        string `json:"riotIdTagLine"`
	ChampionName         string `json:"championName"`
	ChampLevel           int    `json:"champLevel"`
	Kills                int    `json:"kills"`
	Deaths               int    `json:"deaths"`
	Assists              int    `json:"assists"`
	TotalMinionsKilled   int    `json:"totalMinionsKilled"`
	NeutralMinionsKilled int    `json:"neutralMinionsKilled"`
	Item0                int    `json:"item0"`
	Item1                int    `json:"item1"`
	Item2                int    `json:"item2"`
	Item3                int    `json:"item3"`
	Item4                int    `json:"item4"`
	Item5                int    `json:"item5"`
	Item6                int    `json:"item6"`
	Win                  bool   `json:"win"`
	TeamPosition         string `json:"teamPosition"`
}

func (p Participant) KDA() float64 {
	if p.Deaths == 0 {
		return float64(p.Kills + p.Assists)
	}
	return float64(p.Kills+p.Assists) / float64(p.Deaths)
}

func (p Participant) cs() float64 {
	return float64(p.TotalMinionsKilled + p.NeutralMinionsKilled)
}

func (p Participant) itemList() []int {
	return []int{p.Item0, p.Item1, p.Item2, p.Item3, p.Item4, p.Item5, p.Item6}
}

func (m Match) DurationInMinutes() float64 {
	return float64(m.Info.GameDuration) / 60
}
