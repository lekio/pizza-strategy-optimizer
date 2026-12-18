package main

func init() {
	RegisterPizzeria("demo", PizzeriaAtelier)
}

var PizzeriaAtelier = PizzeriaProfile{
	Name: "L'Atelier de la Pizza",
	Rules: PizzeriaRules{
		SizeCm:        40,
		MaxActions:    3,
		AllowRemoval:  true,
		AllowSwap:     true,
		AllowAddition: true,
		AddPriceByFamily: [FamilyCount]int{
			Cheese:    150,
			Vegetable: 100,
			Seasoning: 100,
			MeatFish:  200,
			Egg:       100,
		},
	},
	AvailableSupplements: nil,
	Menu: []Pizza{
		{Name: "Classique", PriceCents: 950, Ingredients: []IngredientID{IngTomatesCerises, IngBasilicFrais}},
		{Name: "Forestière", PriceCents: 1200, Ingredients: []IngredientID{IngChampignons, IngOignons, IngPersillade}},
		{Name: "Montagnarde", PriceCents: 1350, Ingredients: []IngredientID{IngReblochon, IngLardonsFumes, IngOignons}},
		{Name: "Méditerranée", PriceCents: 1300, Ingredients: []IngredientID{IngTomatesConfites, IngOlives, IngCapres, IngPesto}},
		{Name: "Piquante", PriceCents: 1250, Ingredients: []IngredientID{IngChorizo, IngPoivrons, IngHarissa}},
		{Name: "Bolognaise", PriceCents: 1300, Ingredients: []IngredientID{IngViandeHachee, IngOignonsConfits, IngParmesan}},
		{Name: "Douceur", PriceCents: 1150, Ingredients: []IngredientID{IngChevre, IngMiel, IngSaladeRoquette}},
		{Name: "Gourmande", PriceCents: 1450, Ingredients: []IngredientID{IngMozzaBufala, IngJambonCru, IngTomatesCerises, IngRoquefort}},
	},
}
