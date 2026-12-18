# 🍕 Pizza Strategy Optimizer

> Because ordering pizza isn't a leisure activity. It's a constrained optimization problem.

A CLI tool written in Go to find the best pizza modifications (removals, same-family swaps, and paid supplements) across your local pizzerias' menus under personal budget caps, dietary bans, and taste priorities.

## Quickstart

```bash
# Auto-selects the pizzeria if only one is registered
go run .

# Or target a specific pizzeria profile
go run . demo
```

### Sample Output

```text
=== OPTIMAL STRATEGIES : Pizzeria Demo ===
Max Budget : 16.50 €
Scoring model : topping saturation = 40%
Exploration completed in 12.9789ms | 197 consolidated strategies (197 raw)
--------------------------------------------------------------------------------
Rank #1  : Pizza Verde          (Base 13.50 € -> Final 16.50 €)
   Score Efficiency : 0.2110 pts/€
   Actions          : Ajout (+1.00 € : Légumes/Épices) | Ajout (+1.00 € : Légumes/Épices) | Ajout (+1.00 € : Légumes/Épices)
   Best Basket      : champignons, crème de truffe, câpres, oignons, persillade, pesto, poivrons, tomates cerises
   Valid variants   : 84 isomorphic combinations
--------------------------------------------------------------------------------
```

## What It Does

When customizing a pizza from a real-world menu, manual choices often lead to cognitive fatigue, budget leaks, and suboptimal topping density.

This tool models every baseline pizza and permissible customization path as a discrete state tree, pruning invalid branches (allergies, ingredient aversions) and ranking the best macro-strategies by **utility density per euro**:

1. **Taste Constraints:** Enforces mandatory (`Required`) and excluded (`Forbidden`) toppings as hard filters, while weighting remaining ingredients with `LowPriorityCoef` and fine-tuned `HealthMalus` penalties.
2. **Category-Aware Pricing:** Applies asymmetric pricing rules for cheap additions (veggies/seasonings at +1.00 €) vs. expensive ones (meats, cheeses, fish, eggs at +1.50 €).
3. **Macro-Strategy Grouping:** Instead of dumping thousands of near-identical permutations, it groups results into clear tactical instructions (e.g., *"Add 2 vegetables"*) while isolating the single concrete topping combination achieving the highest score.
4. **Surface-Area Normalization:** Scales menu and supplement prices by $(D_{\text{ref}} / D_{\text{pizzeria}})^2$ (`ReferenceSizeCm` vs. `SizeCm`) so smaller pizzas (e.g., 33 cm) are evaluated on an equal square-centimeter budget and efficiency basis against larger reference pizzas (e.g., 40 cm).

## Permissible Actions

From each baseline pizza, the engine explores combinations up to `MaxActions` depth across three toggleable operations (`AllowRemoval`, `AllowSwap`, `AllowAddition`):

1. **Retrait (Free Removal):** Strips `Forbidden` toppings without reducing the base price, or frees up a slot on a base pizza when `MaxToppings` is capped, enabling cross-category replacements when paired with a paid `Ajout`.
2. **Échange (Free Same-Family Swap):** Replaces a non-required base ingredient with another available topping within the same category family without cost penalty.
3. **Ajout (Tiered Addition):** Adds any valid catalog ingredient according to its category supplement cost, within `MaxBudgetCents` and `MaxToppings`.

## How to Customize for Your Local Pizzerias

### 1. Define Canonical Ingredients, Global Preferences and Personal Tastes (`tastes.go`)

Objective facts (ingredient names and their culinary `Family`) are declared as compile-time `IngredientID` constants, giving you **IDE autocompletion and compile-time typo checking** across all restaurant menus.

Pizzeria-agnostic limits and subjective ingredient preferences live in `MyPreferences` and `MyTastes` (any omitted ingredient defaults to a base utility of `1.0`):

```go
const (
	IngChevre      IngredientID = famCheese + "chèvre"
	IngParmesan    IngredientID = famCheese + "parmesan"
	IngEmmental    IngredientID = famCheese + "emmental"
	IngChampignons IngredientID = famVegetable + "champignons"
	IngJambon      IngredientID = famMeatFish + "jambon"
	IngAnchois     IngredientID = famMeatFish + "anchois"
)

// Personal preferences (omitted ingredients default to a base utility of 1.0)
var MyTastes = map[IngredientID]Taste{
	// Required: Must be present on the candidate pizzas
	IngChampignons: {Required: true},

	// Forbidden: Excluded from all candidate pizzas
	IngChevre: {Forbidden: true},

	// Low Priority: Secondary fillers you tolerate, but won't prioritize (Value = LowPriorityCoef)
	IngEmmental: {LowPriority: true},

	// Health Malus: Deduct utility for ultra-processed items (Value = 1.0 - HealthMalus)
	IngJambon: {HealthMalus: 0.20},
}

var MyPreferences = UserPreferences{
	MaxBudgetCents:    1650, // Hard upper limit: 16.50 € (at ReferenceSizeCm)
	ReferenceSizeCm:   40,   // Reference diameter for cross-pizzeria price normalization
	TopLimit:          10,   // Number of strategies to display
	MaxToppings:       20,   // Max total toppings on the final pizza (0 = unlimited)
	LowPriorityCoef:   0.25, // Value multiplier for secondary toppings
	ToppingSaturation: 0.40, // Diminishing returns curve (0.0 = linear, 0.40 = balanced)
	Tastes:            MyTastes,
}
```

### 2. Add a Pizzeria Profile (`pizzeria_<name>.go`)

Create a new Go file for each restaurant and register it via `init()`. Each profile only defines restaurant-specific rules, supplement pricing, and its menu:

```go
package main

func init() {
	RegisterPizzeria("demo", PizzeriaDemo)
}

var PizzeriaDemo = PizzeriaProfile{
	Name: "Pizzeria Demo",
	Rules: PizzeriaRules{
		SizeCm:        40, // Pizza diameter in cm (0 = same as ReferenceSizeCm)
		MaxActions:    3, // Max changes allowed by the pizzeria
		AllowRemoval:  true,
		AllowSwap:     true,
		AllowAddition: true,
		AddPriceByFamily: [FamilyCount]int{
			Cheese:    150, // +1.50 €
			Vegetable: 100, // +1.00 €
			Seasoning: 100, // +1.00 € (automatically grouped with Vegetable)
			MeatFish:  150, // +1.50 €
			Egg:       150, // +1.50 €
		},
	},
	// If nil, all non-forbidden ingredients present on the menu are available as supplements/swaps.
	// Otherwise, explicitly list the ingredients this pizzeria allows as add-ons:
	AvailableSupplements: nil,
	Menu: []Pizza{
		{Name: "Margareta", PriceCents: 1100},
		{Name: "Reine", PriceCents: 1400, Ingredients: []IngredientID{IngChampignons, IngJambon, IngOeuf}},
		{Name: "Verde", PriceCents: 1350, Ingredients: []IngredientID{IngChampignons, IngTomatesCerises, IngPoivrons, IngOignons, IngPesto}},
	},
}
```

## Under the Hood

To avoid combinatorial explosion and terminal output pollution, the engine enforces three design invariants:

* **Per-Pizzeria Bitmask Compilation:**
	Although `tastes.go` can grow indefinitely across dozens of restaurants, `compileRuntime` extracts only the ingredients relevant to the selected pizzeria and maps them onto a compact local `uint64` bitmask (supporting up to 64 distinct toppings per restaurant) with zero heap allocations in the hot loop.
* **Symmetry Breaking via Canonical Pipeline:**
	Applying $K$ actions to a catalog of $N$ ingredients naively leads to a factorial explosion of permutations ($`O(N^K)`$) and cyclic redundancies (e.g, adding and then removing the same ingredient).
	The engine neutralizes this by enforcing a unidirectional, non-reverting pipeline:
	$$\text{Phase 0 (Ordered Removals)} \longrightarrow \text{Phase 1 (Ordered Base Swaps)} \longrightarrow \text{Phase 2 (Ordered Additions)}$$
	Each phase tracks a non-decreasing bit or index cursor (`cursor`), collapsing ordered permutations into unique combinations while restricting swaps strictly to original base ingredients (`p.BaseMask`).
* **Macro-Strategy Equivalence Projection:**
	Rather than flooding the terminal with dozens of nearly identical variants saturating the Top-$`N`$ list (e.g, a pizza duplicated across 10 interchangeable herbs at the same price point), terminal states are projected into a quotient space defined by a stack-allocated canonical key: 
	$$\text{Key} = \Big(\text{BasePizza}, \text{FinalPriceCents}, \text{Sort}(\text{AbstractActionSignatures})\Big)$$

The engine collapses isomorphic trajectories into a single decision-making macro-strategy (e.g., `+2 Vegetables`), while tracking both the total combinatorial multiplicity and the single concrete instance that maximizes actual utility.

## License

This project is licensed under the [GNU General Public License v3.0](https://www.gnu.org/licenses/gpl-3.0.en.html).

See the [LICENSE](LICENSE) file for the full license text.