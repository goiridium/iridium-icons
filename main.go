package main

import (
	"flag"
	"log"
	"strings"

	"github.com/goiridium/iridium-icons/internal/generator"
)

func main() {
	var icons string
	var output string
	var packageName string
	var sourceURL string
	var zipSourceURL string

	flag.StringVar(&icons, "icons", "", "comma-separated Lucide icon names")
	flag.StringVar(&output, "out", "icon/icons/icons_gen.go", "generated Go file")
	flag.StringVar(&packageName, "package", "icons", "generated package name")
	flag.StringVar(&sourceURL, "source", generator.DefaultSourceURL, "Lucide SVG source URL for selected icon generation")
	flag.StringVar(&zipSourceURL, "zip-source", generator.DefaultZipSourceURL, "Lucide source zip URL for full catalogue generation")
	flag.Parse()

	names := strings.FieldsFunc(icons, func(r rune) bool { return r == ',' || r == ' ' })
	if len(names) == 0 {
		if err := generator.GenerateAll(generator.Config{
			Output:         output,
			PackageName:    packageName,
			ZipSourceURL:   zipSourceURL,
			CleanOutputDir: true,
		}); err != nil {
			log.Fatal(err)
		}
		return
	}

	if err := generator.Generate(generator.Config{
		Names:       names,
		Output:      output,
		PackageName: packageName,
		SourceURL:   sourceURL,
	}); err != nil {
		log.Fatal(err)
	}
}
