package main

import (
	"sort"
	"strings"
)

// slashCandidates returns slashCommands entries with the given prefix
// (without "/"), sorted alphabetically. Prefix "" returns all commands.
func slashCandidates(prefix string) []string {
	var out []string
	for _, c := range SlashCommands() {
		if strings.HasPrefix(c, prefix) {
			out = append(out, c)
		}
	}
	sort.Strings(out)
	return out
}

// completeSlashPrefix returns the longest common prefix of all candidates,
// or "" when there are no candidates. Used to fill the textarea on tab.
func completeSlashPrefix(candidates []string) string {
	if len(candidates) == 0 {
		return ""
	}
	common := candidates[0]
	for _, c := range candidates[1:] {
		for !strings.HasPrefix(c, common) {
			common = common[:len(common)-1]
			if common == "" {
				return ""
			}
		}
	}
	return common
}
