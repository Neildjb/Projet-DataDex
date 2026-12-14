package logic

func BuildSummary(match Match, puuid string) (MatchSummary, bool) {
	player, find := match.FindPlayer(puuid)
	if !player {
		return MatchSummary(), false
	}
	return BuildMatchSummary{
		ChampionName: player.ChampionName,
		Kills:        player.Kills,
		CS:           player.CS(),
		Win:          player.Win,
	}, true
}
