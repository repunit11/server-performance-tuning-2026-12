package usecase

import "strings"

var textEntities = strings.NewReplacer(
	"&amp;", "",
	"&lt;", "",
	"&gt;", "",
	"&quot;", "",
	"&#39;", "",
)

// sanitizeText は、外部から取り込んだ文章 (説明文や表示名) を、画面に出せる形に整える。
// HTML タグ・文字参照・制御文字を取り除き、連続する空白を 1 つにまとめる。
func sanitizeText(s string) string {
	s = stripTextTags(s)
	if strings.Contains(s, "&") {
		s = textEntities.Replace(s)
	}

	var cleaned strings.Builder
	start := 0
	space := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < ' ' || c == 0x7f || (c == ' ' && space) {
			cleaned.WriteString(s[start:i])
			start = i + 1
			continue
		}
		space = c == ' '
	}
	if start > 0 {
		cleaned.WriteString(s[start:])
		s = cleaned.String()
	}
	return strings.TrimSpace(s)
}

func stripTextTags(s string) string {
	var cleaned strings.Builder
	start, search := 0, 0
	for {
		open := strings.IndexByte(s[search:], '<')
		if open < 0 {
			break
		}
		open += search
		close := strings.IndexByte(s[open+1:], '>')
		if close < 0 {
			break
		}
		search = open + close + 2
		if close == 0 {
			continue
		}
		cleaned.WriteString(s[start:open])
		start = search
	}
	if start == 0 {
		return s
	}
	cleaned.WriteString(s[start:])
	return cleaned.String()
}

func sanitizeListEpisodes(resp *ListEpisodesResponse) {
	for _, e := range resp.Episodes {
		e.DisplayName = sanitizeText(e.DisplayName)
		e.Description = sanitizeText(e.Description)
	}
	for _, s := range resp.Series {
		s.DisplayName = sanitizeText(s.DisplayName)
		s.Description = sanitizeText(s.Description)
	}
	for _, s := range resp.Seasons {
		s.DisplayName = sanitizeText(s.DisplayName)
	}
}
