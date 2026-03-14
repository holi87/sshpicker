package metadata

import (
	"sort"

	"github.com/holi87/sshpicker/internal/model"
)

func OrderHosts(hosts []model.Host, state State) []model.Host {
	ordered := append([]model.Host(nil), hosts...)
	favorites := make(map[string]struct{}, len(state.Favorites))
	for _, alias := range state.Favorites {
		favorites[alias] = struct{}{}
	}

	recency := make(map[string]int, len(state.Recents))
	for index, alias := range state.Recents {
		recency[alias] = index
	}

	sort.SliceStable(ordered, func(i, j int) bool {
		leftFavorite := isFavorite(ordered[i].Alias, favorites)
		rightFavorite := isFavorite(ordered[j].Alias, favorites)
		if leftFavorite != rightFavorite {
			return leftFavorite
		}

		leftRecent, leftRank := recentRank(ordered[i].Alias, recency)
		rightRecent, rightRank := recentRank(ordered[j].Alias, recency)
		if leftRecent != rightRecent {
			return leftRecent
		}
		if leftRecent && leftRank != rightRank {
			return leftRank < rightRank
		}

		return ordered[i].Alias < ordered[j].Alias
	})

	return ordered
}

func isFavorite(alias string, favorites map[string]struct{}) bool {
	_, ok := favorites[alias]
	return ok
}

func recentRank(alias string, recency map[string]int) (bool, int) {
	rank, ok := recency[alias]
	return ok, rank
}
