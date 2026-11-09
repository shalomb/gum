package cmd

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestOutputProjectsJsonFormat(t *testing.T) {
	tests := []struct {
		name     string
		projects []Project
		want     []map[string]string
	}{
		{
			name: "remote and branch",
			projects: []Project{
				{Path: "/home/user/project1", Remote: "https://github.com/user/repo.git", Branch: "main"},
			},
			want: []map[string]string{
				{"path": "/home/user/project1", "remote": "https://github.com/user/repo.git", "branch": "main"},
			},
		},
		{
			name: "remote only",
			projects: []Project{
				{Path: "/home/user/project2", Remote: "https://github.com/user/repo2.git", Branch: ""},
			},
			want: []map[string]string{
				{"path": "/home/user/project2", "remote": "https://github.com/user/repo2.git"},
			},
		},
		{
			name: "branch only",
			projects: []Project{
				{Path: "/home/user/project3", Remote: "", Branch: "develop"},
			},
			want: []map[string]string{
				{"path": "/home/user/project3", "branch": "develop"},
			},
		},
		{
			name: "path only",
			projects: []Project{
				{Path: "/home/user/project4", Remote: "", Branch: ""},
			},
			want: []map[string]string{
				{"path": "/home/user/project4"},
			},
		},
		{
			name: "special characters in path and remote",
			projects: []Project{
				{Path: `/home/user/"project\path"`, Remote: `https://example.com/"repo\name".git`, Branch: "main"},
			},
			want: []map[string]string{
				{"path": `/home/user/"project\path"`, "remote": `https://example.com/"repo\name".git`, "branch": "main"},
			},
		},
		{
			name: "multiple projects with mixed fields",
			projects: []Project{
				{Path: "/home/user/p1", Remote: "https://example.com/r1.git", Branch: "main"},
				{Path: "/home/user/p2", Remote: "https://example.com/r2.git", Branch: ""},
				{Path: "/home/user/p3", Remote: "", Branch: "develop"},
				{Path: "/home/user/p4", Remote: "", Branch: ""},
			},
			want: []map[string]string{
				{"path": "/home/user/p1", "remote": "https://example.com/r1.git", "branch": "main"},
				{"path": "/home/user/p2", "remote": "https://example.com/r2.git"},
				{"path": "/home/user/p3", "branch": "develop"},
				{"path": "/home/user/p4"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Capture output
			var buf bytes.Buffer
			outputProjectsJsonFormatToWriter(&buf, tt.projects)

			// Parse JSON
			var got []map[string]string
			if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
				t.Fatalf("Failed to parse JSON output: %v\nOutput: %s", err, buf.String())
			}

			// Verify length
			if len(got) != len(tt.want) {
				t.Fatalf("got %d projects, want %d", len(got), len(tt.want))
			}

			// Verify each project
			for i, wantProj := range tt.want {
				gotProj := got[i]

				// Check all wanted fields are present and correct
				for key, wantVal := range wantProj {
					gotVal, exists := gotProj[key]
					if !exists {
						t.Errorf("project[%d]: missing field %q", i, key)
						continue
					}
					if gotVal != wantVal {
						t.Errorf("project[%d].%s = %q, want %q", i, key, gotVal, wantVal)
					}
				}

				// Check no extra fields are present (empty fields should be omitted)
				for key := range gotProj {
					if _, exists := wantProj[key]; !exists {
						t.Errorf("project[%d]: unexpected field %q with value %q", i, key, gotProj[key])
					}
				}
			}
		})
	}
}

// outputProjectsJsonFormatToWriter is a helper function that will be used to refactor
// the existing outputProjectsJsonFormat to take an io.Writer
