package fs_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"text/template"

	"github.com/patrickhuber/go-cross"
	"github.com/patrickhuber/go-cross/arch"
	"github.com/patrickhuber/go-cross/platform"
	feedfs "github.com/patrickhuber/wrangle/internal/feed/fs"
	"gopkg.in/yaml.v3"
)

func TestFeedManifests(t *testing.T) {
	root := os.Getenv("FEED_ROOT")
	target := cross.New()
	repo := feedfs.NewVersionRepository(target.FS(), target.Path(), root)
	tools, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools {
		if !tool.IsDir() {
			continue
		}
		versions, err := os.ReadDir(filepath.Join(root, tool.Name()))
		if err != nil {
			t.Error(err)
			continue
		}
		versionCount := 0
		for _, version := range versions {
			if !version.IsDir() {
				continue
			}
			versionCount++
			t.Run(tool.Name()+"@"+version.Name(), func(t *testing.T) {
				defer func() {
					if err := recover(); err != nil {
						t.Errorf("decoder panic: %v", err)
					}
				}()
				v, err := repo.Get(tool.Name(), version.Name())
				if err != nil {
					t.Fatal(err)
				}
				if v.Manifest.Tool.Name != tool.Name() || v.Version != version.Name() {
					t.Errorf("incorrect tool identity: %s@%s", v.Manifest.Tool.Name, v.Version)
				}
			})
		}
		if versionCount == 0 {
			t.Errorf("%s has no version directories", tool.Name())
		}
	}
}

func TestFeedTemplates(t *testing.T) {
	root := os.Getenv("FEED_ROOT")
	tools, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools {
		if !tool.IsDir() {
			continue
		}
		t.Run(tool.Name(), func(t *testing.T) {
			dir := filepath.Join(root, tool.Name())
			var config struct {
				Platforms []struct {
					Platform      string
					Architectures []string
				}
			}
			data, err := os.ReadFile(filepath.Join(dir, "platforms.yml"))
			if err != nil {
				t.Fatal(err)
			}
			if err := yaml.Unmarshal(data, &config); err != nil {
				t.Fatal(err)
			}
			platforms := make([]map[string]any, 0, len(config.Platforms))
			expectedTargets := 0
			for _, p := range config.Platforms {
				platforms = append(platforms, map[string]any{
					"platform": p.Platform, "architectures": p.Architectures,
				})
				expectedTargets += len(p.Architectures)
			}
			tmpl, err := template.ParseFiles(filepath.Join(dir, "template.yml"))
			if err != nil {
				t.Fatal(err)
			}
			var rendered bytes.Buffer
			if err := tmpl.Execute(&rendered, map[string]any{"version": "1.6", "platforms": platforms}); err != nil {
				t.Fatal(err)
			}
			target := cross.NewTest(platform.Linux, arch.AMD64)
			path := target.Path()
			name := tool.Name()
			versionDir := path.Join("/feed", name, "1.6")
			if err := target.FS().MkdirAll(versionDir, 0755); err != nil {
				t.Fatal(err)
			}
			if err := target.FS().WriteFile(path.Join(versionDir, "tool.yml"), rendered.Bytes(), 0644); err != nil {
				t.Fatal(err)
			}
			repo := feedfs.NewVersionRepository(target.FS(), path, "/feed")
			v, err := repo.Get(name, "1.6")
			if err != nil {
				t.Fatal(err)
			}
			if v.Manifest.Tool.Name != name || v.Version != "1.6" {
				t.Errorf("incorrect tool identity: %s@%s", v.Manifest.Tool.Name, v.Version)
			}
			if len(v.Manifest.Tool.Targets) != expectedTargets {
				t.Errorf("got %d targets, want %d", len(v.Manifest.Tool.Targets), expectedTargets)
			}
		})
	}
}
