package usecase

import (
	"strconv"
	"strings"
)

// parseEpisodeID は "374-745_s1_p3" を ("374-745", 3) に分ける。
func parseEpisodeID(id string) (seriesID string, number int, ok bool) {
	episodeMarker := strings.LastIndex(id, "_p")
	if episodeMarker < 0 {
		return "", 0, false
	}
	episode := id[episodeMarker+2:]
	if episode == "" || strings.Trim(episode, "0123456789") != "" {
		return "", 0, false
	}

	seasonMarker := strings.LastIndex(id[:episodeMarker], "_s")
	if seasonMarker <= 0 {
		return "", 0, false
	}
	series := id[:seasonMarker]
	season := id[seasonMarker+2 : episodeMarker]
	if season == "" || strings.Trim(season, "0123456789") != "" || strings.Contains(series, "\n") {
		return "", 0, false
	}

	n, _ := strconv.Atoi(episode)
	return series, n, true
}
