package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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

func fetchRepoStats(ctx context.Context, client *http.Client, baseURL, repo string) (RepoStats, error) {
	owner, name, err := validateRepo(repo)
	if err != nil {
		return RepoStats{}, err
	}
	url := fmt.Sprintf("%s/repos/%s/%s", strings.TrimRight(baseURL, "/"), owner, name)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return RepoStats{}, fmt.Errorf("fetch repo %s: %w", repo, err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ghstats-cli")
	resp, err := client.Do(req)
	if err != nil {
		return RepoStats{}, fmt.Errorf("get repo %s: %w", repo, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		switch resp.StatusCode {
		case http.StatusNotFound:
			return RepoStats{}, fmt.Errorf("repository %q not found", repo)
		case http.StatusForbidden:
			return RepoStats{}, fmt.Errorf("fetch repo %s: forbidden(possible Github API rate limiting)", repo)
		default:
			return RepoStats{}, fmt.Errorf("fetch repo %s: unexpected status %d", repo, resp.StatusCode)
		}
	}
	stats, err := parseRepoStats(resp.Body)
	if err != nil {
		return RepoStats{}, fmt.Errorf("fetch repo %s: %w", repo, err)
	}
	return stats, nil
}
