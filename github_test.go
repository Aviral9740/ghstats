package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestValidateRepo(t *testing.T) {
	tests := []struct {
		name      string
		repo      string
		wantOwner string
		wantName  string
		wantErr   bool
	}{
		// Valid cases
		{name: "valid meshery repo", repo: "meshery/meshery", wantOwner: "meshery", wantName: "meshery", wantErr: false},
		{name: "valid golang repo", repo: "golang/go", wantOwner: "golang", wantName: "go", wantErr: false},
		{name: "surrounding spaces trimmed", repo: " golang / go ", wantOwner: "golang", wantName: "go", wantErr: false},

		// Invalid cases
		{name: "empty string", repo: "", wantErr: true},
		{name: "missing slash", repo: "meshery", wantErr: true},
		{name: "missing owner", repo: "/meshery", wantErr: true},
		{name: "missing repo name", repo: "meshery/", wantErr: true},
		{name: "too many slashes", repo: "a/b/c", wantErr: true},
		{name: "whitespace only", repo: " / ", wantErr: true},
		{name: "internal spaces", repo: "my org/my repo", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotOwner, gotName, err := validateRepo(tc.repo)
			if (err != nil) != tc.wantErr {
				t.Fatalf("validateRepo(%v) = %v,%v, want %v,%v", tc.repo, gotOwner, gotName, tc.wantOwner, tc.wantName)
			}
			if tc.wantErr {
				return
			}
			if tc.wantOwner != gotOwner || tc.wantName != gotName {
				t.Errorf("validateRepo(%v) = %v,%v, want %v,%v", tc.repo, gotOwner, gotName, tc.wantOwner, tc.wantName)
			}
		})
	}
}

func TestParseRepoStats(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    RepoStats
		wantErr bool
	}{
		{
			name: "valid full JSON",
			input: `{
				"full_name": "meshery/meshery",
				"description": "Cloud native manager",
				"language": "Go",
				"stargazers_count": 6500,
				"forks_count": 2100,
				"open_issues_count": 420,
				"html_url": "https://github.com/meshery/meshery"
			}`,
			want: RepoStats{
				FullName:    "meshery/meshery",
				Description: "Cloud native manager",
				Language:    "Go",
				Stars:       6500,
				Forks:       2100,
				OpenIssues:  420,
				HTMLURL:     "https://github.com/meshery/meshery",
			},
			wantErr: false,
		},
		{
			name: "valid partial JSON",
			input: `{
				"full_name": "golang/go",
				"stargazers_count": 120000
			}`,
			want: RepoStats{
				FullName: "golang/go",
				Stars:    120000,
			},
			wantErr: false,
		},
		{
			name:    "malformed JSON",
			input:   `{bad json`,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRepoStats(strings.NewReader(tc.input))
			if (err != nil) != tc.wantErr {
				t.Fatalf("parseRepoStats() error = %v, wantErr %v", err, tc.wantErr)
			}
			if tc.wantErr {
				return
			}
			if tc.want != got {
				t.Errorf("parseRepoStats(%+v) = %+v, want %+v", tc.input, got, tc.want)
			}
		})
	}

}

func TestFormatRepoStats(t *testing.T) {
	tests := []struct {
		name  string
		stats RepoStats
		want  string
	}{
		{
			name: "all fields populated",
			stats: RepoStats{
				FullName:    "meshery/meshery",
				Description: "Cloud native manager",
				Language:    "Go",
				Stars:       6500,
				Forks:       2100,
				OpenIssues:  420,
				HTMLURL:     "https://github.com/meshery/meshery",
			},
			want: "Repository:  meshery/meshery\n" +
				"Description: Cloud native manager\n" +
				"Language:    Go\n" +
				"Stars:       6500\n" +
				"Forks:       2100\n" +
				"Open Issues: 420\n" +
				"URL:         https://github.com/meshery/meshery\n",
		},
		{
			name: "empty description and language default to N/A",
			stats: RepoStats{
				FullName:   "golang/go",
				Stars:      120000,
				Forks:      17000,
				OpenIssues: 8000,
				HTMLURL:    "https://github.com/golang/go",
			},
			want: "Repository:  golang/go\n" +
				"Description: N/A\n" +
				"Language:    N/A\n" +
				"Stars:       120000\n" +
				"Forks:       17000\n" +
				"Open Issues: 8000\n" +
				"URL:         https://github.com/golang/go\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := formatRepoStats(tc.stats)
			if got != tc.want {
				t.Errorf("got %+v\n, want %+v", got, tc.want)
			}
		})
	}
}

func TestFetchRepoStats(t *testing.T) {
	tests := []struct {
		name          string
		statusCode    int
		body          string
		delay         time.Duration
		timeout       time.Duration
		want          RepoStats
		wantErr       bool
		wantErrSubstr string
		wantDeadline  bool
	}{
		{
			name:       "200 OK",
			statusCode: http.StatusOK,
			body: `{
				"full_name": "meshery/meshery",
				"description": "Cloud native manager",
				"language": "Go",
				"stargazers_count": 6500,
				"forks_count": 2100,
				"open_issues_count": 420,
				"html_url": "https://github.com/meshery/meshery"
			}`,
			timeout: time.Second,
			want: RepoStats{
				FullName:    "meshery/meshery",
				Description: "Cloud native manager",
				Language:    "Go",
				Stars:       6500,
				Forks:       2100,
				OpenIssues:  420,
				HTMLURL:     "https://github.com/meshery/meshery",
			},
			wantErr: false,
		},
		{
			name:          "404 Not Found",
			statusCode:    http.StatusNotFound,
			timeout:       time.Second,
			wantErr:       true,
			wantErrSubstr: "not found",
		},
		{
			name:          "403 Forbidden",
			statusCode:    http.StatusForbidden,
			timeout:       time.Second,
			wantErr:       true,
			wantErrSubstr: "rate limit",
		},
		{
			name:         "request timeout",
			statusCode:   http.StatusOK,
			delay:        150 * time.Millisecond,
			timeout:      30 * time.Millisecond,
			wantErr:      true,
			wantDeadline: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := r.Header.Get("User-Agent"); got != "ghstats-cli" {
					t.Errorf("User-Agent = %q, want %q", got, "ghstats-cli")
				}
				if tc.delay > 0 {
					time.Sleep(tc.delay)
				}
				w.WriteHeader(tc.statusCode)
				fmt.Fprint(w, tc.body)
			}))
			defer srv.Close()
			ctx, cancel := context.WithTimeout(context.Background(), tc.timeout)
			defer cancel()
			got, err := fetchRepoStats(ctx, srv.Client(), srv.URL, "meshery/meshery")
			if (err != nil) != tc.wantErr {
				t.Fatalf("fetchRepoStats() error = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr {
				if tc.wantDeadline && !errors.Is(err, context.DeadlineExceeded) {
					t.Errorf("fetchRepoStats() error = %v, want %v", err, context.DeadlineExceeded)
				}
				if tc.wantErrSubstr != "" && !strings.Contains(strings.ToLower(err.Error()), tc.wantErrSubstr) {
					t.Errorf("fetchRepoStats() error = %q, want substring %q", err.Error(), tc.wantErrSubstr)
				}
				return
			}
			if got != tc.want {
				t.Errorf("fetchRepoStats() = %+v, want %+v", got, tc.want)
			}
		})
	}
}
