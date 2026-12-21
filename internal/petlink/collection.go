package petlink

import "slices"

const Crest = "EconMind"
const Globe = "globe-2026"

// An older collection.json has only Owned. Manual redemptions remain independent
// of the connected account and are never uploaded to another account.
func Items(owned, synced []string) []string {
	items := []string{Crest}
	for _, group := range [][]string{owned, synced} {
		for _, id := range group {
			if id == Globe && !slices.Contains(items, id) {
				items = append(items, id)
			}
		}
	}
	return items
}

func Merge(owned, synced []string, selected string, result Result, first bool) ([]string, string) {
	if result.Status != "connected" && result.Status != "disconnected" {
		return synced, selected
	}
	var incoming []string
	if result.Status == "connected" {
		incoming = Items(nil, result.Charms)[1:]
	}
	if len(incoming) == 0 {
		incoming = nil
	}
	for _, id := range incoming {
		if first || !slices.Contains(synced, id) {
			return incoming, id
		}
	}
	if !slices.Contains(Items(owned, incoming), selected) {
		selected = Crest
	}
	return incoming, selected
}
