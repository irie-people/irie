//go:build !nofounding

// Command schools writes the pages of pies' copies for the web
// (internal/schools, page.go; docs/proposals/common-schools.md and
// american-pie.md): the site's, at site/schools/index.html for Common
// Schools and site/american-pie/index.html for American Pie, whose link
// home is the site itself, and, for each folder named, an index.html
// whose link home is the site's address, as the page's own site has it:
// Common Schools', or with -book american-pie American Pie's. Run it from
// the checkout's top whenever a text, a link, a figure or the page
// changes: TestTheSiteHasThePage fails while a site's copy is stale.
//
//	go run ./tools/schools [-book common-schools|american-pie] [DIR...]
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/schools"
)

func main() {
	name := flag.String("book", "common-schools", "the page the folders named get: common-schools or american-pie")
	flag.Parse()
	books := map[string]schools.Book{"common-schools": schools.CommonSchools, "american-pie": schools.AmericanPie}
	book, ok := books[*name]
	if !ok {
		fail(fmt.Errorf("no book %q: common-schools or american-pie", *name))
	}
	for dir, b := range map[string]schools.Book{"schools": schools.CommonSchools, "american-pie": schools.AmericanPie} {
		if err := write(filepath.Join("site", dir), b, schools.SiteHome); err != nil {
			fail(err)
		}
	}
	for _, dir := range flag.Args() {
		if err := write(dir, book, schools.Home{URL: brand.Site, Text: "Part of " + brand.Name}); err != nil {
			fail(err)
		}
	}
}

func write(dir string, book schools.Book, home schools.Home) error {
	b, err := schools.WebPage(book, home)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, "index.html")
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %s, %d bytes\n", path, len(b))
	return nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "schools:", err)
	os.Exit(1)
}
