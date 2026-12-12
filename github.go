package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type RepoStats struct {
	FullName    string `json:"full_name"`
	Description string `json:"description"`
	Language    string `json:"language"`
	Stars       int    `json:"stargazers_count"`
	Forks       int    `json:"forks_count"`
	OpenIssues  int    `json:"open_issues_count"`
	HTMLURL     string `json:"html_url"`
}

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

func parseRepoStats(r io.Reader) (RepoStats, error) {
	var stats RepoStats
	if err := json.NewDecoder(r).Decode(&stats); err != nil {
		return RepoStats{}, fmt.Errorf("decode repo stats: %w", err)
	}
	return stats, nil
}
