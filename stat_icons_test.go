package main

import (
	"fmt"
	"testing"

	"github.com/damiroha/palbox-editor/internal/paldata"
)

func TestEmbeddedStatIcons(t *testing.T) {
	names := []string{"health", "attack", "defense", "work_speed"}
	for _, work := range paldata.WorkSuitabilities() {
		names = append(names, work.ID)
	}
	for _, name := range names {
		path := fmt.Sprintf("web/stat-icons/%s.webp", name)
		data, err := frontend.ReadFile(path)
		if err != nil || len(data) == 0 {
			t.Errorf("embedded stat icon %s missing or empty: %v", path, err)
		}
	}
}
