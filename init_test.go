// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright (C) 2026 mikuta0407 and buro contributors

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInit(t *testing.T) {
	exists := map[string]string{"old": "Old"}
	var public any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		enc := func(v any) { _ = json.NewEncoder(w).Encode(v) }
		id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/projects/"), ".json")
		switch {
		case r.URL.Path == "/users/current.json":
			enc(map[string]any{"user": map[string]any{"memberships": []any{map[string]any{"project": ref{ID: 9}, "roles": []ref{{ID: 6, Name: "AI"}}}}}})
		case r.URL.Path == "/projects.json" && r.Method == http.MethodPost:
			var in struct {
				Project map[string]any `json:"project"`
			}
			_ = json.NewDecoder(r.Body).Decode(&in)
			public = in.Project["is_public"]
			exists[in.Project["identifier"].(string)], _ = in.Project["name"].(string)
			w.WriteHeader(http.StatusCreated)
		case r.URL.Path == "/projects.json":
			enc(map[string]any{"projects": []project{{Identifier: "old"}}})
		case exists[id] != "":
			enc(map[string]any{"project": project{ID: 9, Identifier: id, Name: exists[id]}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, k := range []string{"BURO_URL", "BURO_API_KEY", "BURO_PROJECT"} {
		t.Setenv(k, "")
	}
	path := filepath.Join(home, "config.json")
	t.Setenv("BURO_CONFIG", path)
	if err := os.WriteFile(path, []byte(`{"url":"`+srv.URL+`","api_key":"k<&>","future":[1],"projects":{"~/a/":"old"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	a, b := filepath.Join(home, "a"), filepath.Join(home, "b")
	for _, d := range []string{a, b} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	buro := func(args ...string) (string, error) {
		var out strings.Builder
		err := run(t.Context(), append([]string{"init"}, args...), strings.NewReader(""), &out)
		return out.String(), err
	}
	fails := func(want string, args ...string) {
		t.Helper()
		if _, err := buro(args...); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%q: %v; want error %q", args, err, want)
		}
	}
	fails("available: old", "new", "-dir", b)
	fails("already mapped", "new", "-create", "-dir", a)
	fails("home directory", "old", "-dir", home)
	fails("home directory", "old", "-dir", "/")
	if len(exists) != 1 {
		t.Fatalf("nothing must be created: %v", exists)
	}

	t.Chdir(b)
	out, err := buro("new", "-create", "-name", "New one")
	if err != nil || !strings.Contains(out, "created project: New one (new)\nyour role: AI\n") || public != false {
		t.Fatalf("create: %q, %v, public %v", out, err, public)
	}
	if out, err := buro("new", "-create"); err != nil || !strings.Contains(out, "found project: New one") {
		t.Fatalf("again: %q, %v", out, err)
	}
	if _, err := buro("new", "-dir", a, "-force"); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfig() // 権限が 600 でなければ失敗する
	if err != nil || cfg.APIKey != "k<&>" || cfg.projectFor(a) != "new" || cfg.projectFor(filepath.Join(b, "sub")) != "new" || len(cfg.Projects) != 2 {
		t.Fatalf("config = %+v, %v", cfg, err)
	}
	if raw, _ := os.ReadFile(path); !strings.Contains(string(raw), `"future"`) || !strings.Contains(string(raw), `"~/b": "new"`) {
		t.Errorf("config file = %s", raw)
	}
}
