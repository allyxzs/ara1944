package main

import "testing"

func TestDemoNortheastMenu(t *testing.T) {
	res, err := planAtlas(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	// acarajé (heat 3) exceeds tolerance 2; moqueca + baião fit in 240 min.
	if res.DishesCount != 2 || res.HeatPeak > 2 {
		t.Fatalf("unexpected menu: %+v", res)
	}
	if res.EstCostTotal != round2(res.CostPerServing*4) {
		t.Fatalf("cost mismatch: %+v", res)
	}
	found := false
	for _, w := range res.Warnings {
		if w == "heat_adjust" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected heat_adjust warning: %v", res.Warnings)
	}
}

func TestAllRegionsAndTimeTight(t *testing.T) {
	for _, region := range regionOrder {
		res, err := planAtlas(AtlasInput{Region: region, Servings: 2, HeatTolerance: 3, MinutesAvailable: 1440})
		if err != nil {
			t.Fatal(err)
		}
		if res.DishesCount != 3 {
			t.Fatalf("%s: expected 3 dishes, got %+v", region, res)
		}
	}
	tight, err := planAtlas(AtlasInput{Region: "south", Servings: 2, HeatTolerance: 3, MinutesAvailable: 60})
	if err != nil {
		t.Fatal(err)
	}
	if tight.DishesCount != 1 {
		t.Fatalf("tight time should pick 1 dish: %+v", tight)
	}
}

func TestValidationAndGrafico(t *testing.T) {
	for _, bad := range []AtlasInput{
		{Region: "atlantis", Servings: 2, HeatTolerance: 1, MinutesAvailable: 120},
		{Region: "south", Servings: 0, HeatTolerance: 1, MinutesAvailable: 120},
		{Region: "south", Servings: 2, HeatTolerance: 9, MinutesAvailable: 120},
		{Region: "south", Servings: 2, HeatTolerance: 1, MinutesAvailable: 5},
	} {
		if _, err := planAtlas(bad); err == nil {
			t.Fatalf("expected error for %+v", bad)
		}
	}
	if graficoSVG() != graficoSVG() {
		t.Fatal("grafico not deterministic")
	}
}
