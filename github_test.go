package main

import (
	"testing"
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
