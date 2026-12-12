package breeding

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

//go:embed pairs.json.gz
var snapshot []byte

const (
	male   = 1
	female = 2
)

type species struct {
	ID      string `json:"id"`
	Genders int    `json:"genders"`
}

// Pair records hold two parent indices, a child index and the allowed
// orientations. Bit 1 allows the first parent to be male, bit 2 female.
type pair [4]int

type Catalog struct {
	Version string    `json:"version"`
	Species []species `json:"species"`
	Pairs   []pair    `json:"pairs"`
	ids     map[string]int
}

var Default = sync.OnceValues(func() (*Catalog, error) {
	reader, err := gzip.NewReader(bytes.NewReader(snapshot))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	var catalog Catalog
	if err := json.NewDecoder(reader).Decode(&catalog); err != nil {
		return nil, err
	}
	catalog.ids = make(map[string]int, len(catalog.Species))
	for index, pal := range catalog.Species {
		catalog.ids[strings.ToLower(pal.ID)] = index
	}
	return &catalog, nil
})

func (c *Catalog) SpeciesIDs() []string {
	ids := make([]string, 0, len(c.Species))
	for _, pal := range c.Species {
		ids = append(ids, pal.ID)
	}
	return ids
}

type Owned struct {
	ID       string   `json:"id"`
	Species  string   `json:"species"`
	Gender   string   `json:"gender"`
	Passives []string `json:"passives"`
}

// FindWithPassives searches for a theoretical route carrying the selected
// traits. It models inheritance, not trait-specific restrictions or odds.
func (c *Catalog) FindWithPassives(targetID string, stock []Owned, traits []string) (Result, error) {
	if len(traits) == 0 {
		return c.Find(targetID, stock)
	}
	if len(traits) > 4 {
		return Result{}, fmt.Errorf("패시브는 최대 4개까지 선택할 수 있습니다")
	}
	target, ok := c.ids[strings.ToLower(targetID)]
	if !ok {
		return Result{}, fmt.Errorf("교배 데이터에서 목표 팰을 찾을 수 없습니다: %s", targetID)
	}
	goalMask := (1 << len(traits)) - 1
	type state struct{ species, gender, mask int }
	available := map[state]*route{}
	result := Result{Steps: []Step{}}
	foundMask := 0
	for _, pal := range stock {
		id, ok := c.ids[strings.ToLower(pal.Species)]
		gender := genderFlag(pal.Gender)
		if !ok || pal.ID == "" || gender == 0 || c.Species[id].Genders&gender == 0 {
			continue
		}
		result.Usable++
		if id == target {
			result.OwnedTarget++
		}
		mask := 0
		for i, trait := range traits {
			for _, existing := range pal.Passives {
				if strings.EqualFold(existing, trait) {
					mask |= 1 << i
				}
			}
		}
		key := state{id, gender, mask}
		foundMask |= mask
		if available[key] == nil {
			available[key] = &route{species: id, gender: gender, ownedID: pal.ID}
		}
	}
	if foundMask != goalMask {
		return result, nil
	}
	for generation := 1; ; generation++ {
		next := map[state]*route{}
		var goal *route
		for _, pair := range c.Pairs {
			for _, gender := range [...]int{male, female} {
				if pair[3]&gender == 0 {
					continue
				}
				for a := 0; a <= goalMask; a++ {
					left := available[state{pair[0], gender, a}]
					if left == nil {
						continue
					}
					for b := 0; b <= goalMask; b++ {
						right := available[state{pair[1], male + female - gender, b}]
						if right == nil {
							continue
						}
						mask := a | b
						parents := [2]*route{left, right}
						if gender == female {
							parents = [2]*route{right, left}
						}
						cost := left.cost + right.cost + 1
						if pair[2] == target && mask == goalMask && (goal == nil || cost < goal.cost) {
							goal = &route{parents: parents, species: target, cost: cost}
						}
						for _, childGender := range [...]int{male, female} {
							key := state{pair[2], childGender, mask}
							if c.Species[pair[2]].Genders&childGender == 0 || available[key] != nil {
								continue
							}
							if old := next[key]; old == nil || cost < old.cost {
								next[key] = &route{parents: parents, species: pair[2], gender: childGender, cost: cost}
							}
						}
					}
				}
			}
		}
		if goal != nil {
			result.Generations = generation
			result.Steps = c.steps(goal)
			return result, nil
		}
		if len(next) == 0 {
			return result, nil
		}
		for key, value := range next {
			available[key] = value
		}
	}
}

type Parent struct {
	Species string `json:"species"`
	Gender  string `json:"gender"`
	OwnedID string `json:"ownedId,omitempty"`
	Step    int    `json:"step,omitempty"`
}

type Step struct {
	No      int       `json:"no"`
	Parents [2]Parent `json:"parents"`
	Child   string    `json:"child"`
	Gender  string    `json:"gender,omitempty"`
}

type Result struct {
	Generations int    `json:"generations"`
	OwnedTarget int    `json:"ownedTarget"`
	Usable      int    `json:"usable"`
	Steps       []Step `json:"steps"`
}

type ParentPair struct {
	Species [2]string `json:"species"`
	Genders [2]string `json:"genders"`
}

func (c *Catalog) ParentsOf(targetID string) ([]ParentPair, error) {
	target, ok := c.ids[strings.ToLower(targetID)]
	if !ok {
		return nil, fmt.Errorf("교배 데이터에서 목표 팰을 찾을 수 없습니다: %s", targetID)
	}
	parents := make([]ParentPair, 0)
	for _, pair := range c.Pairs {
		if pair[2] != target {
			continue
		}
		choice := ParentPair{Species: [2]string{c.Species[pair[0]].ID, c.Species[pair[1]].ID}}
		switch pair[3] {
		case male:
			choice.Genders = [2]string{"Male", "Female"}
		case female:
			choice.Genders = [2]string{"Female", "Male"}
		}
		parents = append(parents, choice)
	}
	return parents, nil
}

type route struct {
	parents [2]*route
	species int
	gender  int
	ownedID string
	cost    int
}

func (c *Catalog) Find(targetID string, stock []Owned) (Result, error) {
	result := Result{Steps: []Step{}}
	target, ok := c.ids[strings.ToLower(targetID)]
	if !ok {
		return result, fmt.Errorf("교배 데이터에서 목표 팰을 찾을 수 없습니다: %s", targetID)
	}
	available := make([][3]*route, len(c.Species))
	for _, pal := range stock {
		id, ok := c.ids[strings.ToLower(pal.Species)]
		if !ok || pal.ID == "" {
			continue
		}
		if id == target {
			result.OwnedTarget++
		}
		gender := genderFlag(pal.Gender)
		if gender == 0 || c.Species[id].Genders&gender == 0 {
			continue
		}
		result.Usable++
		if available[id][gender] == nil {
			available[id][gender] = &route{species: id, gender: gender, ownedID: pal.ID}
		}
	}
	for generation := 1; ; generation++ {
		next := make([][3]*route, len(available))
		var goal *route
		for _, pair := range c.Pairs {
			first, second, child, orientations := pair[0], pair[1], pair[2], pair[3]
			for _, gender := range [...]int{male, female} {
				if orientations&gender == 0 {
					continue
				}
				left, right := available[first][gender], available[second][male+female-gender]
				if left == nil || right == nil {
					continue
				}
				parents := [2]*route{left, right}
				if left.gender == female {
					parents = [2]*route{right, left}
				}
				cost := left.cost + right.cost + 1
				if child == target && (goal == nil || cost < goal.cost) {
					goal = &route{parents: parents, species: child, cost: cost}
				}
				for _, childGender := range [...]int{male, female} {
					if c.Species[child].Genders&childGender == 0 || available[child][childGender] != nil {
						continue
					}
					if previous := next[child][childGender]; previous == nil || cost < previous.cost {
						next[child][childGender] = &route{parents: parents, species: child, gender: childGender, cost: cost}
					}
				}
			}
		}
		if goal != nil {
			result.Generations = generation
			result.Steps = c.steps(goal)
			return result, nil
		}
		advanced := false
		for index, routes := range next {
			for _, gender := range [...]int{male, female} {
				if routes[gender] != nil {
					available[index][gender] = routes[gender]
					advanced = true
				}
			}
		}
		if !advanced {
			return result, nil
		}
	}
}

func (c *Catalog) steps(goal *route) []Step {
	var output []Step
	produced := make(map[*route]int)
	var visit func(*route) Parent
	visit = func(result *route) Parent {
		parent := Parent{Species: c.Species[result.species].ID, Gender: genderName(result.gender), OwnedID: result.ownedID}
		if result.ownedID != "" {
			return parent
		}
		if number, ok := produced[result]; ok {
			parent.Step = number
			return parent
		}
		inputs := [2]Parent{visit(result.parents[0]), visit(result.parents[1])}
		parent.Step = len(output) + 1
		produced[result] = parent.Step
		output = append(output, Step{No: parent.Step, Parents: inputs, Child: parent.Species, Gender: parent.Gender})
		return parent
	}
	visit(goal)
	return output
}

func genderFlag(gender string) int {
	switch strings.ToLower(gender) {
	case "male":
		return male
	case "female":
		return female
	default:
		return 0
	}
}

func genderName(flag int) string {
	switch flag {
	case male:
		return "Male"
	case female:
		return "Female"
	default:
		return ""
	}
}
