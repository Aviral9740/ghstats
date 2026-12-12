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

func formatRepoStats(stats RepoStats) string {
	desc := stats.Description
	lang := stats.Language
	if desc == "" {
		desc = "N/A"
	}
	if lang == "" {
		lang = "N/A"
	}
	return fmt.Sprintf(
		"Repository:  %s\n"+
			"Description: %s\n"+
			"Language:    %s\n"+
			"Stars:       %d\n"+
			"Forks:       %d\n"+
			"Open Issues: %d\n"+
			"URL:         %s\n", stats.FullName, desc, lang, stats.Stars, stats.Forks, stats.OpenIssues, stats.HTMLURL)
}
