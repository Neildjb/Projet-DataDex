package logic

<<<<<<< HEAD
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
=======
import (
	"time"

	"DataDex/model"
)

func BuildSummary(match model.Match, puuid string) (model.MatchSummary, bool) {
	for _, participant := range match.Info.Participants {
		if participant.PUUID != puuid {
			continue
		}

		return model.MatchSummary{
			MatchID:         match.Metadata.MatchID,
			Champion:        participant.ChampionName,
			Position:        participant.TeamPosition,
			Mode:            match.Info.GameMode,
			Kills:           participant.Kills,
			Deaths:          participant.Deaths,
			Assists:         participant.Assists,
			CS:              participant.TotalMinionsKilled + participant.NeutralMinionsKilled,
			Win:             participant.Win,
			DurationSeconds: match.Info.GameDuration,
			Date:            time.UnixMilli(match.Info.GameCreation),
			Items: []int{
				participant.Item0,
				participant.Item1,
				participant.Item2,
				participant.Item3,
				participant.Item4,
				participant.Item5,
				participant.Item6,
			},
		}, true
	}

	return model.MatchSummary{}, false
>>>>>>> handlers
}
