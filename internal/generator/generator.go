package generator

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

const DefaultSourceURL = "https://raw.githubusercontent.com/lucide-icons/lucide/main/icons/%s.svg"
const DefaultZipSourceURL = "https://github.com/lucide-icons/lucide/archive/refs/heads/main.zip"

const maxSVGSize = 128 << 10
const maxZipSize = 64 << 20

var (
	iconNamePattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	packagePattern  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

type Config struct {
	Names          []string
	Output         string
	PackageName    string
	SourceURL      string
	ZipSourceURL   string
	Client         *http.Client
	CleanOutputDir bool
}

func Generate(config Config) error {
	if !packagePattern.MatchString(config.PackageName) {
		return fmt.Errorf("invalid package name %q", config.PackageName)
	}
	if strings.Count(config.SourceURL, "%s") != 1 {
		return errors.New("source URL must contain exactly one %s placeholder")
	}

	names := uniqueNames(config.Names)
	icons := make([]generatedIcon, 0, len(names))
	client := config.Client
	if client == nil {
		client = http.DefaultClient
	}
	for _, name := range names {
		if !iconNamePattern.MatchString(name) {
			return fmt.Errorf("invalid icon name %q", name)
		}
		body, err := fetch(client, fmt.Sprintf(config.SourceURL, name))
		if err != nil {
			return fmt.Errorf("fetch %s: %w", name, err)
		}
		inner, err := svgInner(body)
		if err != nil {
			return fmt.Errorf("parse %s: %w", name, err)
		}
		icons = append(icons, generatedIcon{Name: exportedName(name), SVG: inner})
	}

	contents, err := render(config.PackageName, icons)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(config.Output), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if err := os.WriteFile(config.Output, contents, 0o644); err != nil {
		return fmt.Errorf("write generated icons: %w", err)
	}
	return nil
}

func GenerateAll(config Config) error {
	if !packagePattern.MatchString(config.PackageName) {
		return fmt.Errorf("invalid package name %q", config.PackageName)
	}
	if config.ZipSourceURL == "" {
		config.ZipSourceURL = DefaultZipSourceURL
	}

	client := config.Client
	if client == nil {
		client = http.DefaultClient
	}

	body, err := fetchLimited(client, config.ZipSourceURL, maxZipSize, "Lucide zip exceeds 64 MiB limit")
	if err != nil {
		return fmt.Errorf("fetch Lucide zip: %w", err)
	}
	icons, err := iconsFromZip(body)
	if err != nil {
		return err
	}
	contents, err := render(config.PackageName, icons)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(config.Output), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if config.CleanOutputDir {
		if err := cleanOldGeneratedFiles(filepath.Dir(config.Output), filepath.Base(config.Output)); err != nil {
			return err
		}
	}
	if err := os.WriteFile(config.Output, contents, 0o644); err != nil {
		return fmt.Errorf("write generated icons: %w", err)
	}
	return nil
}

type generatedIcon struct {
	Name string
	SVG  string
}

func fetch(client *http.Client, url string) ([]byte, error) {
	return fetchLimited(client, url, maxSVGSize, "SVG exceeds 128 KiB limit")
}

func fetchLimited(client *http.Client, url string, limit int64, limitError string) ([]byte, error) {
	response, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status %s", response.Status)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return nil, errors.New(limitError)
	}
	return body, nil
}

func iconsFromZip(body []byte) ([]generatedIcon, error) {
	reader, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, fmt.Errorf("read Lucide zip: %w", err)
	}

	icons := make([]generatedIcon, 0, len(reader.File))
	seen := make(map[string]struct{}, len(reader.File))
	for _, file := range reader.File {
		if file.FileInfo().IsDir() || filepath.Ext(file.Name) != ".svg" {
			continue
		}
		if filepath.Base(filepath.Dir(file.Name)) != "icons" {
			continue
		}

		name := strings.TrimSuffix(filepath.Base(file.Name), ".svg")
		if !iconNamePattern.MatchString(name) {
			return nil, fmt.Errorf("invalid icon name %q in Lucide zip", name)
		}
		if _, ok := seen[name]; ok {
			return nil, fmt.Errorf("duplicate icon %q in Lucide zip", name)
		}
		seen[name] = struct{}{}

		contents, err := readZipFile(file)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		inner, err := svgInner(contents)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", name, err)
		}
		icons = append(icons, generatedIcon{Name: exportedName(name), SVG: inner})
	}
	if len(icons) == 0 {
		return nil, errors.New("Lucide zip did not contain any icons")
	}

	sort.Slice(icons, func(i, j int) bool {
		return icons[i].Name < icons[j].Name
	})
	return icons, nil
}

func readZipFile(file *zip.File) ([]byte, error) {
	reader, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	body, err := io.ReadAll(io.LimitReader(reader, maxSVGSize+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxSVGSize {
		return nil, errors.New("SVG exceeds 128 KiB limit")
	}
	return body, nil
}

func cleanOldGeneratedFiles(dir, keep string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read output directory: %w", err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || name == keep {
			continue
		}
		if filepath.Ext(name) != ".templ" && !strings.HasSuffix(name, "_templ.go") {
			continue
		}
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			return fmt.Errorf("remove old generated file %s: %w", name, err)
		}
	}
	return nil
}

func svgInner(svg []byte) (string, error) {
	start := bytes.Index(svg, []byte("<svg"))
	if start < 0 {
		return "", errors.New("missing opening svg tag")
	}
	start += bytes.IndexByte(svg[start:], '>') + 1
	if start == 0 {
		return "", errors.New("unterminated opening svg tag")
	}
	end := bytes.LastIndex(svg, []byte("</svg>"))
	if end < start {
		return "", errors.New("missing closing svg tag")
	}
	return strings.TrimSpace(string(svg[start:end])), nil
}

func uniqueNames(names []string) []string {
	set := make(map[string]struct{}, len(names))
	for _, name := range names {
		set[strings.ToLower(strings.TrimSpace(name))] = struct{}{}
	}
	result := make([]string, 0, len(set))
	for name := range set {
		result = append(result, name)
	}
	sort.Strings(result)
	return result
}

func exportedName(name string) string {
	var result strings.Builder
	for _, part := range strings.Split(name, "-") {
		runes := []rune(part)
		result.WriteRune(unicode.ToUpper(runes[0]))
		result.WriteString(string(runes[1:]))
	}
	return result.String()
}

func render(packageName string, icons []generatedIcon) ([]byte, error) {
	var output strings.Builder
	fmt.Fprintf(&output, "// Code generated by iridium-icons; DO NOT EDIT.\n\npackage %s\n\n", packageName)
	output.WriteString("import \"github.com/iridiumgo/iridium-icons/icon\"\n\n")
	for _, generated := range icons {
		fmt.Fprintf(&output, "const %s icon.Definition = %q\n", generated.Name, generated.SVG)
	}
	formatted, err := format.Source([]byte(output.String()))
	if err != nil {
		return nil, fmt.Errorf("format generated icons: %w", err)
	}
	return formatted, nil
}
