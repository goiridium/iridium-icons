package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/iridiumgo/iridium-icons/internal/generator"
)

func main() {
	var icons string
	var output string
	var packageName string
	var sourceURL string

	flag.StringVar(&icons, "icons", "", "comma-separated Lucide icon names")
	flag.StringVar(&output, "out", "icons/icons_gen.go", "generated Go file")
	flag.StringVar(&packageName, "package", "icons", "generated package name")
	flag.StringVar(&sourceURL, "source", generator.DefaultSourceURL, "Lucide SVG source URL")
	flag.Parse()

	names := strings.FieldsFunc(icons, func(r rune) bool { return r == ',' || r == ' ' })
	if len(names) == 0 {
		fmt.Fprintln(os.Stderr, "no icons selected; pass -icons=house,user,settings")
		flag.Usage()
		os.Exit(2)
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
