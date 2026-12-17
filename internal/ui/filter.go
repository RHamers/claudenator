package ui

import (
	"strings"

	"github.com/sahilm/fuzzy"

	"github.com/RHamers/claudenator/internal/session"
)

type matchKind int

const (
	matchName matchKind = iota + 1
	matchText
	matchPath
	matchFuzzy
)

func (k matchKind) label() string {
	switch k {
	case matchName:
		return "name"
	case matchText:
		return "text"
	case matchPath:
		return "path"
	case matchFuzzy:
		return "fuzzy"
	default:
		return ""
	}
}

func applyFilter(all []session.Session, query string) ([]session.Session, map[string]matchKind) {
	if query == "" {
		return append([]session.Session(nil), all...), nil
	}
	q := strings.ToLower(query)
	result := make([]session.Session, 0, len(all))
	kinds := make(map[string]matchKind, len(all))
	for _, s := range all {
		var kind matchKind
		switch {
		case containsFold(s.Name, q):
			kind = matchName
		case containsFold(s.FirstMessage, q) || containsFold(s.LastMessage, q):
			kind = matchText
		case containsFold(s.Dir, q) || containsFold(s.Branch, q):
			kind = matchPath
		default:
			source := s.Dir + " " + s.Branch + " " + s.Name + " " + s.FirstMessage + " " + s.LastMessage
			if len(fuzzy.Find(query, []string{source})) > 0 {
				kind = matchFuzzy
			}
		}
		if kind == 0 {
			continue
		}
		result = append(result, s)
		kinds[s.ID] = kind
	}
	return result, kinds
}

func containsFold(s, lowerQuery string) bool {
	return strings.Contains(strings.ToLower(s), lowerQuery)
}
