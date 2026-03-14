package main

import (
	"strings"
)

func cleanInput(text string) []string {
	normalized := strings.ToLower(text)
	splitstring := strings.Fields(normalized)
	return splitstring
}
