package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/CrecentMoonBack/nanachi-palsave-editor/internal/breeding"
	"github.com/CrecentMoonBack/nanachi-palsave-editor/internal/paldata"
	"github.com/CrecentMoonBack/nanachi-palsave-editor/internal/palsave"
)

//go:embed web
var frontend embed.FS

func main() {
	port := flag.Int("port", 0, "local port (0 picks a free port)")
	noBrowser := flag.Bool("no-browser", false, "serve the local HTTP API for development without opening a window")
	flag.Parse()
	if !*noBrowser {
		if err := runDesktop(); err != nil {
			log.Fatal(err)
		}
		return
	}

	listener, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		log.Fatal(err)
	}
	address := listener.Addr().String()
	url := "http://" + address
	fmt.Println("Palbox Editor:", url)
	server := &http.Server{Handler: routes(address), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.Serve(listener))
}

type passiveOption struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	English     string `json:"english"`
	Description string `json:"description"`
}

type speciesOption struct {
	passiveOption
	Icon string `json:"icon,omitempty"`
}

type itemOption struct {
	passiveOption
	Icon     string `json:"icon,omitempty"`
	MaxStack int    `json:"maxStack,omitempty"`
}

func routes(address string) http.Handler {
	var worldOperation sync.Mutex
	assets, _ := fs.Sub(frontend, "web")
	mux := http.NewServeMux()
	registerPresets(mux)
	mux.Handle("GET /", http.FileServerFS(assets))
	mux.HandleFunc("GET /pal-icons/{file}", servePalIcon)
	mux.HandleFunc("GET /item-icons/{file}", serveItemIcon)
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /api/worlds", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, discoverWorlds())
	})
	mux.HandleFunc("GET /api/options", func(w http.ResponseWriter, r *http.Request) {
		passives := make([]passiveOption, 0)
		for _, item := range paldata.Passives() {
			passives = append(passives, passiveOption{item.ID, item.NameKO, item.NameEN, item.DescKO})
		}
		skills := make([]passiveOption, 0)
		for _, item := range paldata.SearchSkills("") {
			skills = append(skills, passiveOption{item.ID, item.NameKO, item.NameEN, fmt.Sprintf("%s · 위력 %d", item.Element, item.Power)})
		}
		species := make([]speciesOption, 0)
		for _, item := range paldata.Pals() {
			if item.IsPal && !item.Disabled {
				species = append(species, speciesOption{passiveOption{item.ID, item.NameKO, item.NameEN, ""}, palIcon(item.ID)})
			}
		}
		items := make([]itemOption, 0)
		for _, item := range paldata.Items() {
			items = append(items, itemOption{passiveOption{item.ID, item.NameKO, item.NameEN, ""}, itemIcon(item.ID), item.MaxStackCount})
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"passives": passives, "skills": skills, "species": species, "items": items,
			"work": paldata.WorkSuitabilities(), "maxLevel": palsave.MaxPalLevel,
		})
	})
	mux.HandleFunc("GET /api/breeding/options", func(w http.ResponseWriter, r *http.Request) {
		catalog, err := breeding.Default()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		entries := make([]speciesOption, 0)
		for _, id := range catalog.SpeciesIDs() {
			name, english := id, ""
			if pal, ok := paldata.LookupPal(id); ok && pal.NameKO != "" {
				name, english = pal.NameKO, pal.NameEN
			}
			entries = append(entries, speciesOption{passiveOption{ID: id, Name: name, English: english}, palIcon(id)})
		}
		writeJSON(w, http.StatusOK, map[string]any{"version": catalog.Version, "species": entries})
	})
	mux.HandleFunc("POST /api/breeding", func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Target   string           `json:"target"`
			Owned    []breeding.Owned `json:"owned"`
			Passives []string         `json:"passives"`
		}
		if !readRequest(w, r, &request) {
			return
		}
		catalog, err := breeding.Default()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		result, err := catalog.FindWithPassives(request.Target, request.Owned, request.Passives)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, result)
	})
	mux.HandleFunc("GET /api/breeding/parents", func(w http.ResponseWriter, r *http.Request) {
		catalog, err := breeding.Default()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		parents, err := catalog.ParentsOf(r.URL.Query().Get("target"))
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, parents)
	})
	mux.HandleFunc("POST /api/open", func(w http.ResponseWriter, r *http.Request) {
		if !worldOperation.TryLock() {
			writeError(w, http.StatusConflict, errors.New("다른 세이브 작업이 진행 중입니다"))
			return
		}
		defer worldOperation.Unlock()
		var request struct{ Path string }
		if !readRequest(w, r, &request) {
			return
		}
		world, err := openWorld(request.Path)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, world.view())
	})
	mux.HandleFunc("POST /api/export", func(w http.ResponseWriter, r *http.Request) {
		if !worldOperation.TryLock() {
			writeError(w, http.StatusConflict, errors.New("다른 세이브 작업이 진행 중입니다"))
			return
		}
		defer worldOperation.Unlock()
		var request exportRequest
		if !readRequest(w, r, &request) {
			return
		}
		packed, err := exportWorld(request)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		filename, contentType := exportFileType(request)
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
		w.Header().Set("Content-Length", fmt.Sprint(len(packed)))
		_, _ = w.Write(packed)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		setContentPolicy(w)
		if r.Host != address || (r.Method == http.MethodPost && r.Header.Get("Origin") != "http://"+address) {
			http.Error(w, "This editor only accepts its own local browser session.", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func readRequest(w http.ResponseWriter, r *http.Request, value any) bool {
	if !strings.EqualFold(r.Header.Get("Content-Type"), "application/json") {
		writeError(w, http.StatusUnsupportedMediaType, errors.New("JSON 요청이 필요합니다"))
		return false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		writeError(w, http.StatusBadRequest, errors.New("JSON 요청은 하나여야 합니다"))
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
