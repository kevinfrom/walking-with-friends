package server

import (
	"strings"
	"unicode"
	"walking-with-friends/internal/shared/utils"
)

func cleanName(name string) string {
	name = strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	}, name)
	if r := []rune(name); len(r) > utils.MaxName {
		name = string(r[:utils.MaxName])
	}
	if name = strings.TrimSpace(name); name == "" {
		return "anonymous"
	}
	return name
}
