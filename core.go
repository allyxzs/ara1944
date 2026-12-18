package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Brazilian regional cuisine atlas: fixed dish catalog per region; assembles
// a menu within heat tolerance and time, with cost estimate.
type dish struct {
	name        string
	signature   string
	shopping    string
	minutes     float64
	costServing float64 // demo currency, ingredients
	heat        int     // 0-3
}

var regionOrder = []string{"north", "northeast", "central_west", "southeast", "south"}

var atlas = map[string][]dish{
	"north": {
		{"tacacá", "tucupi, jambu", "tucupi, jambu leaves, dried shrimp, tapioca gum", 60, 14, 2},
		{"pato no tucupi", "tucupi, jambu", "duck, tucupi, jambu, rice", 150, 22, 1},
		{"maniçoba", "cassava leaves", "ground cassava leaves, salted meats, rice", 240, 16, 0},
	},
	"northeast": {
		{"acarajé", "black-eyed peas, dendê oil", "black-eyed peas, onion, dendê oil, vatapá, dried shrimp", 90, 10, 3},
		{"moqueca baiana", "dendê oil, coconut milk", "fish, coconut milk, dendê oil, peppers, tomato, coriander", 70, 20, 1},
		{"baião de dois", "green beans, queijo coalho", "rice, green beans, queijo coalho, dried meat", 60, 11, 0},
	},
	"central_west": {
		{"galinhada com pequi", "pequi", "chicken, pequi, rice, garlic, turmeric", 80, 13, 0},
		{"empadão goiano", "guariroba palm heart", "wheat dough, chicken, guariroba, cheese, olives", 120, 12, 0},
		{"arroz com pequi", "pequi", "rice, pequi, onion, herbs", 45, 8, 1},
	},
	"southeast": {
		{"feijoada", "black beans", "black beans, salted meats, sausage, orange, collard greens, farofa", 180, 15, 0},
		{"pão de queijo", "polvilho, minas cheese", "polvilho, minas cheese, milk, eggs", 50, 6, 0},
		{"virado à paulista", "beans, couve, banana", "beans, rice, couve, fried banana, pork, egg", 75, 12, 0},
	},
	"south": {
		{"churrasco gaúcho", "coarse salt, beef cuts", "beef cuts, coarse salt, farofa, vinaigrette", 120, 26, 0},
		{"barreado", "banana leaves, clay pot", "beef, banana leaves, cassava flour, banana", 300, 17, 0},
		{"arroz carreteiro", "charque (dried beef)", "rice, charque, onion, parsley", 55, 10, 0},
	},
}

type AtlasInput struct {
	Region           string  `json:"region"`
	Servings         float64 `json:"servings"`
	HeatTolerance    float64 `json:"heat_tolerance"`
	MinutesAvailable float64 `json:"minutes_available"`
}

type AtlasResult struct {
	Region               string   `json:"region"`
	Dishes               string   `json:"dishes"`
	DishesCount          int      `json:"dishes_count"`
	SignatureIngredients string   `json:"signature_ingredients"`
	Shopping             string   `json:"shopping"`
	TotalMinutes         float64  `json:"total_minutes"`
	EstCostTotal         float64  `json:"est_cost_total"`
	CostPerServing       float64  `json:"cost_per_serving"`
	HeatPeak             int      `json:"heat_peak"`
	Warnings             []string `json:"warnings"`
}

func demoInput() AtlasInput {
	return AtlasInput{Region: "northeast", Servings: 4, HeatTolerance: 2, MinutesAvailable: 240}
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round2(v float64) float64 { return math.Round(v*100) / 100 }

func planAtlas(in AtlasInput) (AtlasResult, error) {
	dishes, ok := atlas[in.Region]
	if !ok {
		return AtlasResult{}, fmt.Errorf("unknown region: %s", in.Region)
	}
	if in.Servings < 1 || in.Servings > 100 {
		return AtlasResult{}, fmt.Errorf("servings must be in [1, 100]")
	}
	if in.HeatTolerance < 0 || in.HeatTolerance > 3 {
		return AtlasResult{}, fmt.Errorf("heat_tolerance must be in [0, 3]")
	}
	if in.MinutesAvailable < 15 || in.MinutesAvailable > 2880 {
		return AtlasResult{}, fmt.Errorf("minutes_available must be in [15, 2880]")
	}
	sorted := append([]dish{}, dishes...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].minutes < sorted[j].minutes })
	chosen := []dish{}
	totalMin, costPer := 0.0, 0.0
	heatPeak := 0
	heatLeftOut, timeLeftOut := false, false
	for _, d := range sorted {
		if float64(d.heat) > in.HeatTolerance {
			heatLeftOut = true
			continue
		}
		if totalMin+d.minutes > in.MinutesAvailable && len(chosen) > 0 {
			timeLeftOut = true
			continue
		}
		chosen = append(chosen, d)
		totalMin += d.minutes
		costPer += d.costServing
		if d.heat > heatPeak {
			heatPeak = d.heat
		}
	}
	names, sigs, shops := []string{}, []string{}, []string{}
	for _, d := range chosen {
		names = append(names, d.name)
		sigs = append(sigs, d.signature)
		shops = append(shops, d.name+": "+d.shopping)
	}
	warnings := []string{}
	if heatLeftOut {
		warnings = append(warnings, "heat_adjust")
	}
	if totalMin > 180 {
		warnings = append(warnings, "long_cook")
	}
	warnings = append(warnings, "regional_sourcing")
	if timeLeftOut {
		warnings = append(warnings, "time_tight")
	}
	return AtlasResult{
		Region: in.Region, Dishes: strings.Join(names, ", "),
		DishesCount: len(chosen), SignatureIngredients: strings.Join(sigs, "; "),
		Shopping: strings.Join(shops, " | "), TotalMinutes: round1(totalMin),
		EstCostTotal: round2(costPer * in.Servings), CostPerServing: round2(costPer),
		HeatPeak: heatPeak, Warnings: warnings,
	}, nil
}
