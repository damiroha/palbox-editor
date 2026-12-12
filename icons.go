package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

var palPortraits = sync.OnceValue(func() iconCatalog { return readIcons("pals") })
var itemIcons = sync.OnceValue(func() iconCatalog { return readIcons("items") })

func readIcons(folder string) iconCatalog {
	var result iconCatalog
	exe, err := os.Executable()
	if err != nil {
		return result
	}
	result.dir = filepath.Join(filepath.Dir(exe), "assets", folder)
	data, err := os.ReadFile(filepath.Join(result.dir, "index.json"))
	if err != nil {
		result.dir = filepath.Join("assets", folder)
		data, err = os.ReadFile(filepath.Join(result.dir, "index.json"))
		if err != nil {
			return result
		}
	}
	var entries map[string]string
	if err := json.Unmarshal(data, &entries); err != nil {
		return result
	}
	result.entries = make(map[string]string, len(entries))
	result.files = make(map[string]bool)
	for id, file := range entries {
		if !portraitFilename.MatchString(file) {
			continue
		}
		result.entries[strings.ToLower(id)] = file
		result.files[file] = true
	}
	return result
}

var portraitFilename = regexp.MustCompile(`^[a-z0-9_]+\.webp$`)

type iconCatalog struct {
	dir     string
	entries map[string]string
	files   map[string]bool
}

func palIcon(species string) string {
	id := strings.ToLower(species)
	icons := palPortraits().entries
	if file := icons[id]; file != "" {
		return "/pal-icons/" + file
	}
	if file := icons[strings.TrimPrefix(id, "boss_")]; file != "" {
		return "/pal-icons/" + file
	}
	return ""
}

func itemIcon(id string) string {
	if file := itemIcons().entries[strings.ToLower(id)]; file != "" {
		return "/item-icons/" + file
	}
	return ""
}

func servePalIcon(w http.ResponseWriter, r *http.Request) {
	serveIcon(w, r, palPortraits())
}

func serveItemIcon(w http.ResponseWriter, r *http.Request) {
	serveIcon(w, r, itemIcons())
}

func serveIcon(w http.ResponseWriter, r *http.Request, icons iconCatalog) {
	file := r.PathValue("file")
	if !icons.files[file] {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/webp")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	http.ServeFile(w, r, filepath.Join(icons.dir, file))
}
