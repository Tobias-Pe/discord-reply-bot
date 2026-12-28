package models

import "strings"

const (
	MatchTypeExact      = "exact"
	MatchTypeOccurrence = "occurrence"
)

type MessageMatch struct {
	Message      string `json:"to-be-matched"`
	IsExactMatch bool   `json:"match-type"`
}

type CompleteData struct {
	MessageMatch MessageMatch `json:"message-match"`
	Reply        []string     `json:"replies"`
}

// AllMatchChoices check usage before changing order
var AllMatchChoices = []string{MatchTypeExact, MatchTypeOccurrence}

func IsExactMatchChoice(choice string) bool {
	return choice == MatchTypeExact
}

func NormalizeMessage(message string) string {
	return strings.ToLower(strings.TrimSpace(message))
}
