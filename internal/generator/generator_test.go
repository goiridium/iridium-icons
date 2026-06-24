package generator

import (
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
