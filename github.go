package main

import (
	"fmt"
	"strings"
)

func validateRepo(repo string) (owner, name string, err error) {
	parts := strings.Split(repo, "/")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid repo name: %q, expected format: owner/name", repo)
	}
	owner = strings.TrimSpace(parts[0])
	name = strings.TrimSpace(parts[1])
	if owner == "" || name == "" {
		return "", "", fmt.Errorf("invalid repo name: %q, expected format: owner/name", repo)
	}
	if strings.ContainsAny(owner, " \t\n") || strings.ContainsAny(name, " \t\n") {
		return "", "", fmt.Errorf("invalid repo name: %q, expected format: owner/name", repo)
	}
	return owner, name, nil
}
