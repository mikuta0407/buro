// SPDX-License-Identifier: GPL-2.0-or-later
// Copyright (C) 2026 mikuta0407 and buro contributors

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// initProject はディレクトリをプロジェクトに対応づける。-create なら、無いときに非公開で作る。
func (a *app) initProject(ctx context.Context, id string) error {
	dir := a.o.dir
	if dir == "" {
		dir = "."
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if st, err := os.Stat(dir); err != nil {
		return err
	} else if !st.IsDir() {
		return fmt.Errorf("%s is not a directory", dir)
	}
	home, _ := os.UserHomeDir()
	if home != "" && within(home, dir) {
		return fmt.Errorf("refusing to map %s: it contains the whole home directory", dir)
	}
	// 消せないプロジェクトを作ってから失敗しないよう、対応づけを先に確かめる
	for d, p := range a.cfg.Projects {
		if expandHome(d) == dir && p != id && !a.o.force {
			return fmt.Errorf("%s is already mapped to %q (use -force to change it)", dir, p)
		}
	}

	p, err := a.c.project(ctx, id)
	verb := "found"
	if errors.Is(err, errNotFound) {
		if !a.o.create {
			return a.unknownProject(ctx, id)
		}
		name := a.o.name
		if name == "" {
			name = id
		}
		in := map[string]any{"project": map[string]any{"identifier": id, "name": name, "is_public": false}}
		if err := a.c.do(ctx, http.MethodPost, "/projects.json", nil, in, nil); err != nil {
			return fmt.Errorf("%w (the user needs a role with the permission to create projects in at least one project)", err)
		}
		if p, err = a.c.project(ctx, id); err != nil {
			return fmt.Errorf("created, but it cannot be read: %w", err)
		}
		verb = "created"
	}
	if err != nil {
		return err
	}
	roles, err := a.c.rolesIn(ctx, p.ID)
	if err != nil {
		return err
	}
	if len(roles) == 0 {
		roles = []string{"none: ask an administrator to add this user to the project"}
	}
	fmt.Fprintf(a.out, "%s project: %s (%s)\nyour role: %s\n", verb, p.Name, p.Identifier, strings.Join(roles, ", "))

	path, err := saveMapping(dir, p.Identifier)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "mapped %s in %s\n", dir, path)
	return nil
}

func (a *app) unknownProject(ctx context.Context, id string) error {
	list, err := a.c.projects(ctx)
	if err != nil {
		return err
	}
	var ids []string
	for _, p := range list {
		ids = append(ids, p.Identifier)
	}
	return fmt.Errorf("no project %q (available: %s); use -create [-name NAME] to create it", id, strings.Join(ids, ", "))
}

// rolesIn はプロジェクトでの自分のロールの名前。
func (c *client) rolesIn(ctx context.Context, projectID int64) ([]string, error) {
	var r struct {
		User struct {
			Memberships []struct {
				Project ref   `json:"project"`
				Roles   []ref `json:"roles"`
			} `json:"memberships"`
		} `json:"user"`
	}
	if err := c.do(ctx, http.MethodGet, "/users/current.json", url.Values{"include": {"memberships"}}, nil, &r); err != nil {
		return nil, err
	}
	var names []string
	for _, m := range r.User.Memberships {
		if m.Project.ID == projectID {
			for _, role := range m.Roles {
				names = append(names, role.Name)
			}
		}
	}
	return names, nil
}

// saveMapping は設定ファイルの projects だけを書き換える。知らない項目も残す。
func saveMapping(dir, id string) (string, error) {
	path, err := configPath()
	if err != nil {
		return "", err
	}
	if p, err := filepath.EvalSymlinks(path); err == nil {
		path = p
	}
	all := map[string]json.RawMessage{}
	b, err := os.ReadFile(path) //nolint:gosec // 利用者自身の設定ファイル
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if err == nil {
		if err := json.Unmarshal(b, &all); err != nil {
			return "", fmt.Errorf("%s: %w", path, err)
		}
	}
	projects := map[string]string{}
	if v, ok := all["projects"]; ok {
		if err := json.Unmarshal(v, &projects); err != nil {
			return "", fmt.Errorf("%s: projects: %w", path, err)
		}
	}
	if projects == nil { // "projects": null
		projects = map[string]string{}
	}
	for d := range projects {
		if expandHome(d) == dir {
			delete(projects, d)
		}
	}
	key := dir
	if home, err := os.UserHomeDir(); err == nil && within(dir, home) {
		if rel, err := filepath.Rel(home, dir); err == nil {
			key = "~/" + filepath.ToSlash(rel)
		}
	}
	projects[key] = id
	if all["projects"], err = marshal(projects); err != nil {
		return "", err
	}
	if b, err = marshal(all); err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	// 途中で止まっても API キーを失わないよう、別名で書いてから置き換える（CreateTemp は 600）
	f, err := os.CreateTemp(filepath.Dir(path), ".config-*.json")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name()) //nolint:errcheck // 成功したときは残っていない
	_, err = f.Write(b)
	if err := errors.Join(err, f.Close()); err != nil {
		return "", err
	}
	return path, os.Rename(f.Name(), path)
}

func marshal(v any) ([]byte, error) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	err := e.Encode(v)
	return b.Bytes(), err
}
