// Command sync mirrors the folder structure of the source language (en/) into
// the translation folders (ja/, ph/), creating placeholder pages for anything
// that has not been translated yet.
//
//	go run .            # sync using the current directory as the repo root
//	go run . -root ..   # sync a repo root somewhere else
package main

import (
	"flag"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

const sourceLang = "en"

var targetLangs = []string{"ja", "ph"}

var langLabels = map[string]string{
	"en": "English",
	"ja": "Japanese",
	"ph": "Filipino",
}

const placeholderTemplate = "# %s\n" +
	"\n" +
	"> **This file needs to be translated to %s.**\n" +
	">\n" +
	"> Source: [`%s/%s`](%s%s/%s)\n" +
	"\n" +
	"*Translation pending...*\n"

type entryKind int

const (
	kindDir entryKind = iota
	kindFile
)

// entry is a directory or markdown file below a language folder. Its path is
// relative to that folder and always uses forward slashes.
type entry struct {
	kind entryKind
	path string
}

// getRelativePaths walks dir and returns every sub-directory and every markdown
// file it contains, as paths relative to base. A missing directory yields no
// entries rather than an error, so a language folder that does not exist yet is
// simply treated as empty.
func getRelativePaths(dir, base string) ([]entry, error) {
	items, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	// os.ReadDir sorts by byte value, which would put "README.md" before
	// "build-tools.md". Sort case-insensitively instead so the log reads in the
	// order a file browser shows the folder.
	sort.SliceStable(items, func(i, j int) bool {
		a, b := strings.ToLower(items[i].Name()), strings.ToLower(items[j].Name())
		if a != b {
			return a < b
		}
		return items[i].Name() < items[j].Name()
	})

	var results []entry
	for _, item := range items {
		fullPath := filepath.Join(dir, item.Name())
		rel, err := filepath.Rel(base, fullPath)
		if err != nil {
			return nil, err
		}
		relPath := filepath.ToSlash(rel)

		switch {
		case item.IsDir():
			results = append(results, entry{kind: kindDir, path: relPath})
			nested, err := getRelativePaths(fullPath, base)
			if err != nil {
				return nil, err
			}
			results = append(results, nested...)
		case strings.HasSuffix(item.Name(), ".md"):
			results = append(results, entry{kind: kindFile, path: relPath})
		}
	}
	return results, nil
}

func createPlaceholder(relFilePath, lang string) string {
	label, ok := langLabels[lang]
	if !ok {
		label = lang
	}

	title := strings.TrimSuffix(path.Base(relFilePath), ".md")
	if title == "README" {
		// Title a README after the folder it documents; the root one is "Home".
		title = strings.TrimSuffix(relFilePath, "README.md")
		if title == "" {
			title = "Home"
		}
	}

	// Climb out of the language folder before descending into the source one:
	// one ".." per path segment, so the link works at any nesting depth.
	upToRoot := strings.Repeat("../", strings.Count(relFilePath, "/")+1)

	return fmt.Sprintf(placeholderTemplate, title, label, sourceLang, relFilePath, upToRoot, sourceLang, relFilePath)
}

func sync(root string) error {
	sourceDir := filepath.Join(root, sourceLang)
	if _, err := os.Stat(sourceDir); err != nil {
		return fmt.Errorf("Source directory %q not found.", sourceLang+"/")
	}

	entries, err := getRelativePaths(sourceDir, sourceDir)
	if err != nil {
		return err
	}

	sourceSet := make(map[string]bool, len(entries))
	for _, e := range entries {
		sourceSet[e.path] = true
	}

	totalCreatedDirs := 0
	totalCreatedFiles := 0

	for _, lang := range targetLangs {
		langDir := filepath.Join(root, lang)
		createdDirs := 0
		createdFiles := 0
		inSync := 0

		for _, e := range entries {
			targetPath := filepath.Join(langDir, filepath.FromSlash(e.path))

			if e.kind == kindDir {
				if _, err := os.Stat(targetPath); err != nil {
					if err := os.MkdirAll(targetPath, 0o755); err != nil {
						return err
					}
					fmt.Printf("  [+] Created directory: %s/%s\n", lang, e.path)
					createdDirs++
				}
				continue
			}

			if _, err := os.Stat(targetPath); err != nil {
				if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
					return err
				}
				if err := os.WriteFile(targetPath, []byte(createPlaceholder(e.path, lang)), 0o644); err != nil {
					return err
				}
				fmt.Printf("  [+] Created file:      %s/%s\n", lang, e.path)
				createdFiles++
			} else {
				inSync++
			}
		}

		// Check for files in target that don't exist in source
		targetEntries, err := getRelativePaths(langDir, langDir)
		if err != nil {
			return err
		}

		fmt.Printf("\n[%s] Summary:\n", strings.ToUpper(lang))
		fmt.Printf("  Directories created: %d\n", createdDirs)
		fmt.Printf("  Files created:       %d\n", createdFiles)
		fmt.Printf("  Files in sync:       %d\n", inSync)

		orphaned := make([]entry, 0)
		for _, e := range targetEntries {
			if !sourceSet[e.path] {
				orphaned = append(orphaned, e)
			}
		}
		if len(orphaned) > 0 {
			fmt.Printf("  Orphaned entries (exist in %s/ but not in %s/):\n", lang, sourceLang)
			for _, o := range orphaned {
				fmt.Printf("    [!] %s/%s\n", lang, o.path)
			}
		}

		totalCreatedDirs += createdDirs
		totalCreatedFiles += createdFiles
	}

	fmt.Println("\n--- Overall ---")
	if totalCreatedDirs == 0 && totalCreatedFiles == 0 {
		fmt.Println("All language folders are in sync!")
	} else {
		fmt.Printf("Created %d directories and %d files.\n", totalCreatedDirs, totalCreatedFiles)
	}
	return nil
}

func main() {
	root := flag.String("root", ".", "repository root that contains the language folders")
	flag.Parse()

	if err := sync(*root); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
