package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/CrecentMoonBack/nanachi-palsave-editor/internal/paldata"
	"github.com/CrecentMoonBack/nanachi-palsave-editor/internal/palsave"
)

type preset struct {
	Kind string   `json:"kind"`
	Name string   `json:"name"`
	IDs  []string `json:"ids"`
}

func registerPresets(mux *http.ServeMux) {
	var lock sync.Mutex
	mux.HandleFunc("GET /api/presets", func(w http.ResponseWriter, r *http.Request) {
		lock.Lock()
		defer lock.Unlock()
		list, _, err := readPresets()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, list)
	})
	mux.HandleFunc("POST /api/presets", func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Preset preset `json:"preset"`
			Delete bool   `json:"delete"`
		}
		if !readRequest(w, r, &request) {
			return
		}
		item := request.Preset
		item.Name = strings.TrimSpace(item.Name)
		if err := validatePreset(item, request.Delete); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		lock.Lock()
		defer lock.Unlock()
		list, path, err := readPresets()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		list = slices.DeleteFunc(list, func(existing preset) bool {
			return existing.Kind == item.Kind && existing.Name == item.Name
		})
		if !request.Delete {
			if len(list) >= 100 {
				writeError(w, http.StatusBadRequest, errors.New("프리셋은 최대 100개까지 저장할 수 있습니다"))
				return
			}
			list = append([]preset{item}, list...)
		}
		if err := writePresets(path, list); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, list)
	})
}

func readPresets() ([]preset, string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return nil, "", err
	}
	path := filepath.Join(config, "PalboxEditor", "presets.json")
	list := make([]preset, 0)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return list, path, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &list)
	}
	return list, path, err
}

func writePresets(path string, list []preset) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "presets-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encodeErr := json.NewEncoder(file).Encode(list)
	if err := errors.Join(encodeErr, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func validatePreset(item preset, remove bool) error {
	if item.Name == "" || utf8.RuneCountInString(item.Name) > 60 {
		return errors.New("프리셋 이름은 1~60자로 입력해 주세요")
	}
	limit := 4
	switch item.Kind {
	case "passives":
	case "skills":
		limit = palsave.MaxEquipWaza
	default:
		return errors.New("프리셋 종류를 확인해 주세요")
	}
	if remove {
		return nil
	}
	if len(item.IDs) < 1 || len(item.IDs) > limit {
		return fmt.Errorf("프리셋에 1~%d개 항목을 넣을 수 있습니다", limit)
	}
	seen := make(map[string]bool, len(item.IDs))
	for _, id := range item.IDs {
		_, known := paldata.LookupPassive(id)
		if item.Kind == "skills" {
			_, known = paldata.LookupSkill(id)
		}
		if !known || seen[id] {
			return fmt.Errorf("알 수 없거나 중복된 항목: %s", id)
		}
		seen[id] = true
	}
	return nil
}
