package generator

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateSelectedIcons(t *testing.T) {
	output := filepath.Join(t.TempDir(), "selected", "icons_gen.go")
	err := Generate(Config{
		Names:       []string{"user-round", "house", "house"},
		Output:      output,
		PackageName: "appicons",
		SourceURL:   "https://example.test/%s.svg",
		Client: &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			name := strings.TrimSuffix(strings.TrimPrefix(request.URL.Path, "/"), ".svg")
			return &http.Response{
				StatusCode: http.StatusOK,
				Status:     "200 OK",
				Body:       io.NopCloser(strings.NewReader(`<svg viewBox="0 0 24 24"><path data-name="` + name + `"/></svg>`)),
			}, nil
		})},
	})
	if err != nil {
		t.Fatal(err)
	}
	generated, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	contents := string(generated)
	for _, expected := range []string{"package appicons", "const House icon.Definition", "const UserRound icon.Definition"} {
		if !strings.Contains(contents, expected) {
			t.Errorf("generated file does not contain %q", expected)
		}
	}
	if strings.Count(contents, "const House ") != 1 {
		t.Error("duplicate selections should generate one declaration")
	}
}

func TestGenerateAllDownloadsZipAndCleansOldTemplOutput(t *testing.T) {
	dir := t.TempDir()
	output := filepath.Join(dir, "icons_gen.go")
	oldTempl := filepath.Join(dir, "old.templ")
	oldTemplGo := filepath.Join(dir, "old_templ.go")
	if err := os.WriteFile(oldTempl, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(oldTemplGo, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}

	zipBody := lucideZip(t, map[string]string{
		"house":      `<svg viewBox="0 0 24 24"><path d="M3 12l9-9 9 9"/></svg>`,
		"user-round": `<svg viewBox="0 0 24 24"><circle cx="12" cy="8" r="4"/></svg>`,
	})
	err := GenerateAll(Config{
		Output:         output,
		PackageName:    "icons",
		ZipSourceURL:   "https://example.test/lucide.zip",
		CleanOutputDir: true,
		Client: &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Status:     "200 OK",
				Body:       io.NopCloser(bytes.NewReader(zipBody)),
			}, nil
		})},
	})
	if err != nil {
		t.Fatal(err)
	}

	generated, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	contents := string(generated)
	for _, expected := range []string{"const House icon.Definition", "const UserRound icon.Definition"} {
		if !strings.Contains(contents, expected) {
			t.Errorf("generated file does not contain %q", expected)
		}
	}
	for _, oldFile := range []string{oldTempl, oldTemplGo} {
		if _, err := os.Stat(oldFile); !os.IsNotExist(err) {
			t.Errorf("old generated file %s was not removed", oldFile)
		}
	}
}

func lucideZip(t *testing.T, icons map[string]string) []byte {
	t.Helper()

	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, svg := range icons {
		file, err := writer.Create("lucide-main/icons/" + name + ".svg")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write([]byte(svg)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func TestGenerateRejectsUnsafeIconName(t *testing.T) {
	err := Generate(Config{
		Names:       []string{"../secret"},
		Output:      filepath.Join(t.TempDir(), "icons.go"),
		PackageName: "icons",
		SourceURL:   "https://example.com/%s.svg",
	})
	if err == nil || !strings.Contains(err.Error(), "invalid icon name") {
		t.Fatalf("expected invalid icon name error, got %v", err)
	}
}
