package breeding

import "testing"

func TestGenderLockedPair(t *testing.T) {
	catalog, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ target, cat, fox string }{
		{"CatMage_Fire", "Female", "Male"},
		{"FoxMage_Dark", "Male", "Female"},
	} {
		result, err := catalog.Find(test.target, []Owned{{ID: "cat", Species: "CatMage", Gender: test.cat}, {ID: "fox", Species: "FoxMage", Gender: test.fox}})
		if err != nil || result.Generations != 1 || len(result.Steps) != 1 || result.Steps[0].Parents[0].Gender != "Male" {
			t.Fatalf("direct %s: %+v, %v", test.target, result, err)
		}
		result, err = catalog.Find(test.target, []Owned{{ID: "cat", Species: "CatMage", Gender: test.fox}, {ID: "fox", Species: "FoxMage", Gender: test.cat}})
		if err != nil || result.Generations == 1 {
			t.Fatalf("invalid direct gender pair %s: %+v, %v", test.target, result, err)
		}
	}
}

func TestParentsOfUsesAllSpeciesAndPreservesGenderLocks(t *testing.T) {
	catalog, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	parents, err := catalog.ParentsOf("CatMage_Fire")
	if err != nil {
		t.Fatal(err)
	}
	locked := false
	for _, pair := range parents {
		if pair.Species == [2]string{"CatMage", "FoxMage"} {
			locked = pair.Genders == [2]string{"Female", "Male"}
		}
	}
	if !locked {
		t.Fatal("fixed CatMage and FoxMage gender orientation not listed")
	}
	parents, err = catalog.ParentsOf("KingWhale")
	if err != nil || len(parents) != 0 {
		t.Fatalf("non-breedable target: %+v, %v", parents, err)
	}
}

func TestIntermediateGenderAndGeneration(t *testing.T) {
	catalog := Catalog{
		Species: []species{{"A", 3}, {"B", 3}, {"C", 3}, {"D", 3}},
		ids:     map[string]int{"a": 0, "b": 1, "c": 2, "d": 3},
		Pairs:   []pair{{0, 1, 2, male}, {2, 1, 3, male}},
	}
	stock := []Owned{{ID: "a1", Species: "a", Gender: "Male"}, {ID: "b1", Species: "B", Gender: "Female"}}
	result, err := catalog.Find("D", stock)
	if err != nil || result.Generations != 2 || len(result.Steps) != 2 {
		t.Fatalf("two-generation route: %+v, %v", result, err)
	}
	if result.Steps[0].Child != "C" || result.Steps[0].Gender != "Male" || result.Steps[1].Parents[0].Step != 1 {
		t.Fatalf("intermediate parent mismatch: %+v", result.Steps)
	}
	if result.Steps[0].Parents[1].OwnedID != "b1" || result.Steps[1].Parents[1].OwnedID != "b1" {
		t.Fatalf("owned parent should be reusable: %+v", result.Steps)
	}
	stock[1].Gender = ""
	result, err = catalog.Find("D", stock)
	if err != nil || len(result.Steps) != 0 || result.Usable != 1 {
		t.Fatalf("unknown gender should not be treated as a usable parent: %+v, %v", result, err)
	}
}

func TestFindWithPassivesTracksInheritance(t *testing.T) {
	catalog := Catalog{
		Species: []species{{"A", 3}, {"B", 3}, {"C", 3}, {"D", 3}},
		ids:     map[string]int{"a": 0, "b": 1, "c": 2, "d": 3},
		Pairs:   []pair{{0, 1, 2, male}, {2, 1, 3, male}},
	}
	stock := []Owned{
		{ID: "a", Species: "A", Gender: "Male", Passives: []string{"first"}},
		{ID: "b", Species: "B", Gender: "Female", Passives: []string{"second"}},
	}
	result, err := catalog.FindWithPassives("D", stock, []string{"first", "second"})
	if err != nil || result.Generations != 2 || len(result.Steps) != 2 {
		t.Fatalf("expected inherited traits in two generations: %+v, %v", result, err)
	}
	result, err = catalog.FindWithPassives("D", stock, []string{"missing"})
	if err != nil || len(result.Steps) != 0 {
		t.Fatalf("missing trait must not produce a route: %+v, %v", result, err)
	}
}
