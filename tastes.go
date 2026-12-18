package main

type Family uint8

const (
	Cheese Family = iota
	Vegetable
	Seasoning
	MeatFish
	Egg
	FamilyCount
)

func (f Family) String() string {
	switch f {
	case Cheese:
		return "Cheese"
	case Vegetable:
		return "Vegetable"
	case Seasoning:
		return "Seasoning"
	case MeatFish:
		return "MeatFish"
	case Egg:
		return "Egg"
	default:
		return "Unknown"
	}
}

func (f Family) LabelFR() string {
	switch f {
	case Cheese:
		return "Fromages"
	case Vegetable:
		return "Légumes"
	case Seasoning:
		return "Épices"
	case MeatFish:
		return "Viandes"
	case Egg:
		return "Œufs"
	default:
		return "Autres"
	}
}

type IngredientID string

const (
	famCheese    = "C:"
	famVegetable = "V:"
	famSeasoning = "S:"
	famMeatFish  = "M:"
	famEgg       = "E:"
)

func (id IngredientID) Name() string {
	if len(id) < 3 {
		panic("IngredientID invalide : " + string(id))
	}
	return string(id[2:])
}

func (id IngredientID) Family() Family {
	if len(id) < 3 {
		panic("IngredientID invalide : " + string(id))
	}
	switch id[:2] {
	case famCheese:
		return Cheese
	case famVegetable:
		return Vegetable
	case famSeasoning:
		return Seasoning
	case famMeatFish:
		return MeatFish
	case famEgg:
		return Egg
	default:
		panic("préfixe de famille invalide : " + string(id))
	}
}

const (
	// Cheeses
	IngChevre      IngredientID = famCheese + "chèvre"
	IngRoquefort   IngredientID = famCheese + "Roquefort"
	IngParmesan    IngredientID = famCheese + "parmesan"
	IngMozzaBufala IngredientID = famCheese + "Mozza di bufala"
	IngBurrata     IngredientID = famCheese + "burrata"
	IngEmmental    IngredientID = famCheese + "emmental"
	IngReblochon   IngredientID = famCheese + "reblochon"
	IngCamembert   IngredientID = famCheese + "camembert"

	// Veggies
	IngChampignons     IngredientID = famVegetable + "champignons"
	IngCapres          IngredientID = famVegetable + "câpres"
	IngTomatesCerises  IngredientID = famVegetable + "tomates cerises"
	IngPoivrons        IngredientID = famVegetable + "poivrons"
	IngOignonsConfits  IngredientID = famVegetable + "oignons confits"
	IngOignons         IngredientID = famVegetable + "oignons"
	IngTomatesConfites IngredientID = famVegetable + "tomates confites"
	IngSaladeRoquette  IngredientID = famVegetable + "salade roquette"
	IngPureePDT        IngredientID = famVegetable + "purée de pommes de terre"

	// Sauces / Seasonings
	IngHarissa      IngredientID = famSeasoning + "harissa"
	IngSauceBlanche IngredientID = famSeasoning + "sauce blanche"
	IngPesto        IngredientID = famSeasoning + "pesto"
	IngPersillade   IngredientID = famSeasoning + "persillade"
	IngBasilicFrais IngredientID = famSeasoning + "basilic frais"
	IngJusDeCitron  IngredientID = famSeasoning + "jus de citron"
	IngCremeTruffe  IngredientID = famSeasoning + "crème de truffe"
	IngMiel         IngredientID = famSeasoning + "miel"

	// Meats / Fishs
	IngAnchois      IngredientID = famMeatFish + "anchois"
	IngJambon       IngredientID = famMeatFish + "jambon"
	IngChorizo      IngredientID = famMeatFish + "chorizo"
	IngMerguez      IngredientID = famMeatFish + "merguez"
	IngViandeHachee IngredientID = famMeatFish + "viande hachée"
	IngThon         IngredientID = famMeatFish + "thon"
	IngKebab        IngredientID = famMeatFish + "kebab"
	IngSaumonFume   IngredientID = famMeatFish + "saumon fumé"
	IngLardonsFumes IngredientID = famMeatFish + "lardons fumés"
	IngLardons      IngredientID = famMeatFish + "lardons"
	IngPouletMarine IngredientID = famMeatFish + "poulet mariné"

	// Eggs
	IngOeuf IngredientID = famEgg + "œuf"

	// Cheeses
	IngGorgonzola IngredientID = famCheese + "gorgonzola"

	// Veggies
	IngAubergine IngredientID = famVegetable + "aubergine"
	IngArtichaut IngredientID = famVegetable + "artichaut"
	IngOlives    IngredientID = famVegetable + "olives"

	// Sauces / Seasonings
	IngAneth IngredientID = famSeasoning + "aneth"

	// Meats / Fishs
	IngPepperoni   IngredientID = famMeatFish + "pepperoni"
	IngJambonCru   IngredientID = famMeatFish + "jambon cru"
	IngCoppa       IngredientID = famMeatFish + "coppa"
	IngPouletCurry IngredientID = famMeatFish + "poulet curry"

	// Cheeses
	IngFeta IngredientID = famCheese + "feta"

	// Veggies / Nuts
	IngNoix     IngredientID = famVegetable + "noix"
	IngPistache IngredientID = famVegetable + "pistache"

	// Sauces / Seasonings
	IngCoriandre  IngredientID = famSeasoning + "coriandre"
	IngHuileOlive IngredientID = famSeasoning + "huile d'olive"

	// Meats / Fishs
	IngMortadelle IngredientID = famMeatFish + "mortadelle"
)

type Taste struct {
	Required    bool
	Forbidden   bool
	LowPriority bool
	HealthMalus float64
}

var MyTastes = map[IngredientID]Taste{
	// Cheeses
	IngChevre:    {Forbidden: true},
	IngRoquefort: {Forbidden: true},
	IngEmmental:  {LowPriority: true},

	// Veggies
	IngPureePDT: {Forbidden: true},

	// Sauces / Seasonings
	IngHarissa:      {LowPriority: true},
	IngSauceBlanche: {LowPriority: true},
	IngBasilicFrais: {Forbidden: true},
	IngJusDeCitron:  {LowPriority: true},
	IngMiel:         {Forbidden: true},

	// Meats / Fishs
	IngAnchois:      {Forbidden: true},
	IngJambon:       {HealthMalus: 0.20},
	IngChorizo:      {LowPriority: true},
	IngMerguez:      {LowPriority: true},
	IngThon:         {Forbidden: true},
	IngSaumonFume:   {Forbidden: true},
	IngLardonsFumes: {Forbidden: true},
	IngLardons:      {HealthMalus: 0.25},
	IngMortadelle:   {HealthMalus: 0.25},
	IngPepperoni:    {LowPriority: true},
	IngJambonCru:    {HealthMalus: 0.05},
	IngCoppa:        {HealthMalus: 0.10},

	// Eggs
	IngOeuf: {LowPriority: true},
}

type UserPreferences struct {
	MaxBudgetCents    int
	ReferenceSizeCm   int
	TopLimit          int
	MaxToppings       int
	LowPriorityCoef   float64
	ToppingSaturation float64
	Tastes            map[IngredientID]Taste
}

var MyPreferences = UserPreferences{
	MaxBudgetCents:    1650,
	ReferenceSizeCm:   40,
	TopLimit:          10,
	MaxToppings:       20,
	LowPriorityCoef:   0.25,
	ToppingSaturation: 0.40,
	Tastes:            MyTastes,
}
