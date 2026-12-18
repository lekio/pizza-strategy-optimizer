package main

import (
	"cmp"
	"fmt"
	"iter"
	"math"
	"math/bits"
	"os"
	"slices"
	"strings"
	"time"
)

const (
	MaxActionsCap = 8
	ValueScale    = 10_000
)

type Pizza struct {
	Name        string
	PriceCents  int
	Ingredients []IngredientID
}

type PizzeriaRules struct {
	SizeCm           int // (0 = same as ReferenceSizeCm)
	MaxActions       int
	AllowRemoval     bool
	AllowSwap        bool
	AllowAddition    bool
	AddPriceByFamily [FamilyCount]int
}

type PizzeriaProfile struct {
	Name                 string
	Rules                PizzeriaRules
	AvailableSupplements []IngredientID
	Menu                 []Pizza
}

var registry = make(map[string]PizzeriaProfile)

func RegisterPizzeria(slug string, profile PizzeriaProfile) {
	if _, exists := registry[slug]; exists {
		panic("pizzeria déjà enregistrée : " + slug)
	}
	registry[slug] = profile
}

type CompiledIngredient struct {
	Name      string
	Fam       Family
	Taste     Taste
	ID        uint8
	ValScaled int64
}

type CompiledPizza struct {
	Index      int
	Name       string
	PriceCents int
	BaseMask   uint64
}

type RuntimeData struct {
	ProfileName        string
	Rules              PizzeriaRules
	Prefs              UserPreferences
	PriceScale         float64
	ScaledAddPrice     [FamilyCount]int
	Ingredients        []CompiledIngredient
	ForbiddenMask      uint64
	RequiredMask       uint64
	ZeroValMask        uint64
	MissingRequired    []string
	AllowedAddList     []uint8
	FamilyAddMasks     [FamilyCount]uint64
	AddPriceGroupID    [FamilyCount]uint8
	AddPriceGroupLabel [FamilyCount]string
	SwapGroupLabel     [FamilyCount]string
	Menu               []CompiledPizza
}

func compileRuntime(profile PizzeriaProfile, prefs UserPreferences) *RuntimeData {
	rules := profile.Rules
	if rules.MaxActions > MaxActionsCap {
		panic("PizzeriaRules.MaxActions dépasse MaxActionsCap")
	}

	usedSet := make(map[IngredientID]struct{})
	for _, p := range profile.Menu {
		for _, ingID := range p.Ingredients {
			_ = ingID.Family()
			usedSet[ingID] = struct{}{}
		}
	}
	for _, ingID := range profile.AvailableSupplements {
		_ = ingID.Family()
		usedSet[ingID] = struct{}{}
	}

	if len(usedSet) > 64 {
		panic(fmt.Sprintf("capacité maximale de 64 ingrédients dépassée pour %s (%d)", profile.Name, len(usedSet)))
	}

	supplementSet := make(map[IngredientID]bool)
	if len(profile.AvailableSupplements) > 0 {
		for _, ingID := range profile.AvailableSupplements {
			supplementSet[ingID] = true
		}
	} else {
		for ingID := range usedSet {
			supplementSet[ingID] = true
		}
	}

	localKeys := make([]IngredientID, 0, len(usedSet))
	for k := range usedSet {
		localKeys = append(localKeys, k)
	}
	slices.Sort(localKeys)

	rd := &RuntimeData{
		ProfileName: profile.Name,
		Rules:       rules,
		Prefs:       prefs,
		Ingredients: make([]CompiledIngredient, len(localKeys)),
		Menu:        make([]CompiledPizza, len(profile.Menu)),
	}

	priceScale := 1.0
	if rules.SizeCm > 0 && prefs.ReferenceSizeCm > 0 && rules.SizeCm != prefs.ReferenceSizeCm {
		ratio := float64(prefs.ReferenceSizeCm) / float64(rules.SizeCm)
		priceScale = ratio * ratio
	}
	rd.PriceScale = priceScale

	scalePrice := func(cents int) int {
		if priceScale == 1.0 {
			return cents
		}
		return int(math.Round(float64(cents) * priceScale))
	}

	for f := range FamilyCount {
		rawPrice := rules.AddPriceByFamily[f]
		rd.ScaledAddPrice[f] = scalePrice(rawPrice)

		rep := f
		var labels []string
		for other := range FamilyCount {
			if rules.AddPriceByFamily[other] == rawPrice {
				if other < rep {
					rep = other
				}
				labels = append(labels, other.LabelFR())
			}
		}
		joinedLabels := strings.Join(labels, "/")
		rd.AddPriceGroupID[f] = uint8(rep)
		rd.AddPriceGroupLabel[f] = fmt.Sprintf("Ajout (+%.2f € : %s)", float64(rawPrice)/100.0, joinedLabels)
		rd.SwapGroupLabel[f] = fmt.Sprintf("Échange (%s)", joinedLabels)
	}
	keyToID := make(map[IngredientID]uint8, len(localKeys))
	for i, ingKey := range localKeys {
		taste := prefs.Tastes[ingKey]
		if taste.Forbidden && taste.Required {
			panic("ingrédient à la fois Forbidden et Required : " + ingKey.Name())
		}
		fam := ingKey.Family()
		id := uint8(i)

		val := 1.0
		if taste.LowPriority {
			val = prefs.LowPriorityCoef
		}
		val = max(0.0, val-taste.HealthMalus)

		valScaled := int64(math.Round(val * ValueScale))
		if valScaled == 0 {
			rd.ZeroValMask |= (1 << id)
		}

		rd.Ingredients[i] = CompiledIngredient{
			Name:      ingKey.Name(),
			Fam:       fam,
			Taste:     taste,
			ID:        id,
			ValScaled: valScaled,
		}
		keyToID[ingKey] = id

		if taste.Forbidden {
			rd.ForbiddenMask |= (1 << id)
		} else if supplementSet[ingKey] {
			rd.AllowedAddList = append(rd.AllowedAddList, id)
			rd.FamilyAddMasks[fam] |= (1 << id)
		}
		if taste.Required {
			rd.RequiredMask |= (1 << id)
		}
	}

	for ingKey, taste := range prefs.Tastes {
		if taste.Required {
			if _, exists := keyToID[ingKey]; !exists {
				rd.MissingRequired = append(rd.MissingRequired, ingKey.Name())
			}
		}
	}
	slices.Sort(rd.MissingRequired)

	slices.SortFunc(rd.AllowedAddList, func(a, b uint8) int {
		return strings.Compare(rd.Ingredients[a].Name, rd.Ingredients[b].Name)
	})

	for i, p := range profile.Menu {
		var mask uint64
		for _, ingKey := range p.Ingredients {
			mask |= (1 << keyToID[ingKey])
		}
		rd.Menu[i] = CompiledPizza{
			Index:      i,
			Name:       p.Name,
			PriceCents: scalePrice(p.PriceCents),
			BaseMask:   mask,
		}
	}

	return rd
}

type ActionType uint8

const (
	ActNone ActionType = iota
	ActRemoval
	ActSwap
	ActAddition
)

type ActionCompact struct {
	Type  ActionType
	Group uint8
}

func (a ActionCompact) Signature(rd *RuntimeData) string {
	switch a.Type {
	case ActRemoval:
		return "Retrait"
	case ActSwap:
		return rd.SwapGroupLabel[a.Group]
	case ActAddition:
		return rd.AddPriceGroupLabel[a.Group]
	default:
		return ""
	}
}

type StrategyKey struct {
	PizzaIdx   int
	PriceCents int
	Acts       [MaxActionsCap]ActionCompact
}

type GroupedStrategy struct {
	Key             StrategyKey
	PizzaName       string
	BasePriceCents  int
	FinalPriceCents int
	ActionCount     int
	BestValScaled   int64
	BestMask        uint64
	TotalCombos     int
}

type OutcomeKey struct {
	PizzaIdx        int
	FinalPriceCents int
	BestValScaled   int64
}

type ConsolidatedStrategy struct {
	PizzaName       string
	BasePriceCents  int
	FinalPriceCents int
	MinActionCount  int
	BestValScaled   int64
	BestMask        uint64
	TotalCombos     int
	ActionsDesc     string
}

func (s *ConsolidatedStrategy) Efficiency() float64 {
	if s.FinalPriceCents <= 0 {
		return 0
	}
	return (float64(s.BestValScaled) / ValueScale) / (float64(s.FinalPriceCents) / 100.0)
}

func IterateBits(mask uint64) iter.Seq[uint8] {
	return func(yield func(uint8) bool) {
		for m := mask; m != 0; m &= m - 1 {
			if !yield(uint8(bits.TrailingZeros64(m))) {
				return
			}
		}
	}
}

func computeValScaled(rd *RuntimeData, mask uint64) int64 {
	var total int64
	for id := range IterateBits(mask) {
		total += rd.Ingredients[id].ValScaled
	}
	if total <= 0 || rd.Prefs.ToppingSaturation <= 0 {
		return total
	}
	exponent := max(0.05, 1.0-rd.Prefs.ToppingSaturation)
	rawPoints := float64(total) / ValueScale
	adjustedPoints := math.Pow(rawPoints, exponent)
	return int64(math.Round(adjustedPoints * ValueScale))
}

type ActionBuffer struct {
	Acts [MaxActionsCap]ActionCompact
	Len  int
}

func (ab *ActionBuffer) Push(act ActionCompact) {
	ab.Acts[ab.Len] = act
	ab.Len++
}

func (ab *ActionBuffer) CanonicalKey(pizzaIdx, priceCents int) StrategyKey {
	k := StrategyKey{
		PizzaIdx:   pizzaIdx,
		PriceCents: priceCents,
		Acts:       ab.Acts,
	}
	for i := 1; i < ab.Len; i++ {
		x := k.Acts[i]
		j := i - 1
		for j >= 0 && (k.Acts[j].Type > x.Type || (k.Acts[j].Type == x.Type && k.Acts[j].Group > x.Group)) {
			k.Acts[j+1] = k.Acts[j]
			j--
		}
		k.Acts[j+1] = x
	}
	return k
}

func activeActions(k StrategyKey) []ActionCompact {
	n := 0
	for n < MaxActionsCap && k.Acts[n].Type != ActNone {
		n++
	}
	return k.Acts[:n]
}

func formatActionSlice(rd *RuntimeData, acts []ActionCompact) string {
	if len(acts) == 0 {
		return "Aucune modification"
	}
	parts := make([]string, len(acts))
	for i, a := range acts {
		parts[i] = a.Signature(rd)
	}
	slices.Sort(parts)
	return strings.Join(parts, " | ")
}

func subtractMultiset(full, sub []ActionCompact) ([]ActionCompact, bool) {
	if len(sub) > len(full) {
		return nil, false
	}
	rem := make([]ActionCompact, 0, len(full)-len(sub))
	i, j := 0, 0
	for i < len(full) && j < len(sub) {
		if full[i] == sub[j] {
			i++
			j++
		} else if full[i].Type < sub[j].Type || (full[i].Type == sub[j].Type && full[i].Group < sub[j].Group) {
			rem = append(rem, full[i])
			i++
		} else {
			return nil, false
		}
	}
	if j < len(sub) {
		return nil, false
	}
	rem = append(rem, full[i:]...)
	return rem, true
}

func isUniformActionSlice(acts []ActionCompact) bool {
	for i := 1; i < len(acts); i++ {
		if acts[i] != acts[0] {
			return false
		}
	}
	return true
}

func formatOptionalExtras(rd *RuntimeData, extras [][]ActionCompact) string {
	if len(extras) == 0 {
		return ""
	}

	uniformCounts := make(map[ActionCompact]map[int]bool)
	mixedSet := make(map[string]struct{})

	for _, rem := range extras {
		if len(rem) == 0 {
			continue
		}
		if isUniformActionSlice(rem) {
			act := rem[0]
			if uniformCounts[act] == nil {
				uniformCounts[act] = make(map[int]bool)
			}
			uniformCounts[act][len(rem)] = true
		} else {
			mixedSet[formatActionSlice(rd, rem)] = struct{}{}
		}
	}

	parts := make([]string, 0, len(uniformCounts)+len(mixedSet))
	for act, countSet := range uniformCounts {
		counts := make([]int, 0, len(countSet))
		for c := range countSet {
			counts = append(counts, c)
		}
		slices.Sort(counts)

		sig := act.Signature(rd)
		minC, maxC := counts[0], counts[len(counts)-1]
		switch {
		case len(counts) == 1 && minC == 1:
			parts = append(parts, sig)
		case len(counts) == 1:
			parts = append(parts, fmt.Sprintf("%dx %s", minC, sig))
		case maxC-minC == len(counts)-1:
			parts = append(parts, fmt.Sprintf("%d à %dx %s", minC, maxC, sig))
		default:
			labels := make([]string, len(counts))
			for i, c := range counts {
				labels[i] = fmt.Sprintf("%dx", c)
			}
			parts = append(parts, fmt.Sprintf("%s %s", strings.Join(labels, "/"), sig))
		}
	}

	for desc := range mixedSet {
		parts = append(parts, desc)
	}

	slices.Sort(parts)
	return " [Optionnel : " + strings.Join(parts, " ; ") + "]"
}

func consolidateStrategies(rd *RuntimeData, raw []*GroupedStrategy) []*ConsolidatedStrategy {
	groups := make(map[OutcomeKey][]*GroupedStrategy, len(raw))
	for _, s := range raw {
		ok := OutcomeKey{
			PizzaIdx:        s.Key.PizzaIdx,
			FinalPriceCents: s.FinalPriceCents,
			BestValScaled:   s.BestValScaled,
		}
		groups[ok] = append(groups[ok], s)
	}

	out := make([]*ConsolidatedStrategy, 0, len(groups))
	for _, g := range groups {
		slices.SortFunc(g, func(a, b *GroupedStrategy) int {
			if a.ActionCount != b.ActionCount {
				return a.ActionCount - b.ActionCount
			}
			for i := range MaxActionsCap {
				if a.Key.Acts[i].Type != b.Key.Acts[i].Type {
					return int(a.Key.Acts[i].Type) - int(b.Key.Acts[i].Type)
				}
				if a.Key.Acts[i].Group != b.Key.Acts[i].Group {
					return int(a.Key.Acts[i].Group) - int(b.Key.Acts[i].Group)
				}
			}
			return 0
		})

		base := g[0]
		baseActs := activeActions(base.Key)
		totalCombos := base.TotalCombos

		var rawOptionals [][]ActionCompact
		var alternatives []string
		seenAlt := make(map[string]struct{})

		for _, other := range g[1:] {
			totalCombos += other.TotalCombos
			otherActs := activeActions(other.Key)
			if rem, ok := subtractMultiset(otherActs, baseActs); ok && len(rem) > 0 {
				rawOptionals = append(rawOptionals, rem)
			} else {
				desc := formatActionSlice(rd, otherActs)
				if _, dup := seenAlt[desc]; !dup {
					seenAlt[desc] = struct{}{}
					alternatives = append(alternatives, desc)
				}
			}
		}

		slices.Sort(alternatives)

		fullDesc := formatActionSlice(rd, baseActs)
		if len(alternatives) > 0 {
			fullDesc += " OU " + strings.Join(alternatives, " OU ")
		}
		fullDesc += formatOptionalExtras(rd, rawOptionals)

		out = append(out, &ConsolidatedStrategy{
			PizzaName:       base.PizzaName,
			BasePriceCents:  base.BasePriceCents,
			FinalPriceCents: base.FinalPriceCents,
			MinActionCount:  base.ActionCount,
			BestValScaled:   base.BestValScaled,
			BestMask:        base.BestMask,
			TotalCombos:     totalCombos,
			ActionsDesc:     fullDesc,
		})
	}

	return out
}

func selectPizzeria() PizzeriaProfile {
	slugs := make([]string, 0, len(registry))
	for k := range registry {
		slugs = append(slugs, k)
	}
	slices.Sort(slugs)

	if len(slugs) == 0 {
		fmt.Fprintln(os.Stderr, "Erreur : aucune pizzeria enregistrée.")
		os.Exit(1)
	}

	target := ""
	if len(os.Args) > 1 {
		target = os.Args[1]
	} else if len(slugs) == 1 {
		target = slugs[0]
	} else {
		fmt.Fprintf(os.Stderr, "Usage: go run . <pizzeria>\nPizzerias disponibles : %s\n", strings.Join(slugs, ", "))
		os.Exit(1)
	}

	profile, ok := registry[target]
	if !ok {
		fmt.Fprintf(os.Stderr, "Pizzeria inconnue : %q\nDisponibles : %s\n", target, strings.Join(slugs, ", "))
		os.Exit(1)
	}
	return profile
}

func main() {
	profile := selectPizzeria()
	start := time.Now()
	rd := compileRuntime(profile, MyPreferences)

	if len(rd.MissingRequired) > 0 {
		fmt.Printf("Aucune stratégie possible pour %s : ingrédient(s) obligatoire(s) absent(s) de la carte (%s)\n",
			rd.ProfileName, strings.Join(rd.MissingRequired, ", "))
		return
	}

	strategiesMap := make(map[StrategyKey]*GroupedStrategy, 4096)

	var explore func(p CompiledPizza, mask uint64, blockedAddMask uint64, priceCents int, phase int, cursor uint8, actions ActionBuffer, hasValuableRemoval bool)
	explore = func(p CompiledPizza, mask uint64, blockedAddMask uint64, priceCents int, phase int, cursor uint8, actions ActionBuffer, hasValuableRemoval bool) {
		withinToppings := rd.Prefs.MaxToppings <= 0 || bits.OnesCount64(mask) <= rd.Prefs.MaxToppings
		validRemoval := !hasValuableRemoval || (rd.Prefs.MaxToppings > 0 && bits.OnesCount64(mask) == rd.Prefs.MaxToppings)
		if withinToppings && validRemoval && priceCents <= rd.Prefs.MaxBudgetCents && (mask&rd.ForbiddenMask) == 0 && (mask&rd.RequiredMask) == rd.RequiredMask {
			valScaled := computeValScaled(rd, mask)
			key := actions.CanonicalKey(p.Index, priceCents)

			if strat, exists := strategiesMap[key]; exists {
				strat.TotalCombos++
				if valScaled > strat.BestValScaled || (valScaled == strat.BestValScaled && mask < strat.BestMask) {
					strat.BestValScaled = valScaled
					strat.BestMask = mask
				}
			} else {
				strategiesMap[key] = &GroupedStrategy{
					Key:             key,
					PizzaName:       p.Name,
					BasePriceCents:  p.PriceCents,
					FinalPriceCents: priceCents,
					ActionCount:     actions.Len,
					BestValScaled:   valScaled,
					BestMask:        mask,
					TotalCombos:     1,
				}
			}
		}

		remActions := rd.Rules.MaxActions - actions.Len
		if remActions <= 0 || bits.OnesCount64(rd.RequiredMask & ^mask) > remActions {
			return
		}

		// Phase 0 : REMOVAL
		if rd.Rules.AllowRemoval && phase <= 0 {
			validBasePool := mask & p.BaseMask & ^rd.ForbiddenMask & ^rd.RequiredMask
			remPool := mask & rd.ForbiddenMask
			if rd.Prefs.MaxToppings > 0 {
				remPool |= validBasePool
			} else {
				remPool |= validBasePool & rd.ZeroValMask
			}
			remCandidates := remPool & ^((uint64(1) << cursor) - 1)
			for id := range IterateBits(remCandidates) {
				nextActions := actions
				nextActions.Push(ActionCompact{Type: ActRemoval, Group: 0})
				isValuable := ((rd.ForbiddenMask | rd.ZeroValMask) & (1 << id)) == 0
				explore(p, mask & ^(1<<id), blockedAddMask|(1<<id), priceCents, 0, id+1, nextActions, hasValuableRemoval || isValuable)
			}
		}

		// Phase 1 : SWAP
		if rd.Rules.AllowSwap && phase <= 1 {
			startBit := uint8(0)
			if phase == 1 {
				startBit = cursor
			}
			swapSourceCandidates := (mask & p.BaseMask & ^rd.RequiredMask) & ^((uint64(1) << startBit) - 1)
			for id := range IterateBits(swapSourceCandidates) {
				fam := rd.Ingredients[id].Fam
				famCandidates := rd.FamilyAddMasks[fam] & ^mask

				for newID := range IterateBits(famCandidates) {
					nextActions := actions
					nextActions.Push(ActionCompact{Type: ActSwap, Group: rd.AddPriceGroupID[fam]})
					explore(p, (mask & ^(1<<id))|(1<<newID), blockedAddMask|(1<<id), priceCents, 1, id+1, nextActions, hasValuableRemoval)
				}
			}
		}

		// Phase 2 : ADDITION
		if rd.Rules.AllowAddition && (rd.Prefs.MaxToppings <= 0 || bits.OnesCount64(mask) < rd.Prefs.MaxToppings) {
			startAdd := 0
			if phase == 2 {
				startAdd = int(cursor)
			}
			unavailable := mask | blockedAddMask
			for i := startAdd; i < len(rd.AllowedAddList); i++ {
				addID := rd.AllowedAddList[i]
				if (unavailable & (1 << addID)) != 0 {
					continue
				}

				fam := rd.Ingredients[addID].Fam
				nextPrice := priceCents + rd.ScaledAddPrice[fam]
				if nextPrice <= rd.Prefs.MaxBudgetCents {
					nextActions := actions
					nextActions.Push(ActionCompact{Type: ActAddition, Group: rd.AddPriceGroupID[fam]})
					explore(p, mask|(1<<addID), blockedAddMask, nextPrice, 2, uint8(i+1), nextActions, hasValuableRemoval)
				}
			}
		}
	}

	for _, p := range rd.Menu {
		explore(p, p.BaseMask, 0, p.PriceCents, 0, 0, ActionBuffer{}, false)
	}

	rawList := make([]*GroupedStrategy, 0, len(strategiesMap))
	for _, strat := range strategiesMap {
		rawList = append(rawList, strat)
	}

	list := consolidateStrategies(rd, rawList)

	slices.SortFunc(list, func(a, b *ConsolidatedStrategy) int {
		lhs := a.BestValScaled * int64(b.FinalPriceCents)
		rhs := b.BestValScaled * int64(a.FinalPriceCents)
		if lhs != rhs {
			return cmp.Compare(rhs, lhs)
		}
		if a.FinalPriceCents != b.FinalPriceCents {
			return a.FinalPriceCents - b.FinalPriceCents
		}
		if a.MinActionCount != b.MinActionCount {
			return a.MinActionCount - b.MinActionCount
		}
		if a.TotalCombos != b.TotalCombos {
			return b.TotalCombos - a.TotalCombos
		}
		if c := strings.Compare(a.PizzaName, b.PizzaName); c != 0 {
			return c
		}
		return cmp.Compare(a.BestMask, b.BestMask)
	})

	elapsed := time.Since(start)

	fmt.Printf("=== OPTIMAL STRATEGIES : %s ===\n", rd.ProfileName)
	maxNormEuros := float64(rd.Prefs.MaxBudgetCents) / 100.0
	if rd.PriceScale != 1.0 {
		fmt.Printf("Max Budget : %.2f € (ref. %dcm | menu %dcm, coeff ×%.2f -> real cap %.2f €)\n",
			maxNormEuros, rd.Prefs.ReferenceSizeCm, rd.Rules.SizeCm, rd.PriceScale, maxNormEuros/rd.PriceScale)
	} else {
		fmt.Printf("Max Budget : %.2f €\n", maxNormEuros)
	}

	if rd.Prefs.ToppingSaturation > 0 {
		fmt.Printf("Scoring model : topping saturation = %.0f%%\n", rd.Prefs.ToppingSaturation*100)
	}

	if len(list) == 0 {
		fmt.Println("No pizza satisfies all constraints (budget, max actions, required ingredients).")
		return
	}

	fmt.Printf("Exploration completed in %v | %d consolidated strategies (%d raw)\n", elapsed, len(list), len(rawList))
	fmt.Println("--------------------------------------------------------------------------------")

	for i, s := range list[:min(len(list), rd.Prefs.TopLimit)] {
		normBaseEuros := float64(s.BasePriceCents) / 100.0
		normFinalEuros := float64(s.FinalPriceCents) / 100.0
		realBaseEuros := math.Round((normBaseEuros/rd.PriceScale)*100) / 100
		realFinalEuros := math.Round((normFinalEuros/rd.PriceScale)*100) / 100

		var bestIngNames []string
		for id := range IterateBits(s.BestMask) {
			bestIngNames = append(bestIngNames, rd.Ingredients[id].Name)
		}
		slices.Sort(bestIngNames)

		basket := "(base seule)"
		if len(bestIngNames) > 0 {
			basket = strings.Join(bestIngNames, ", ")
		}

		if rd.PriceScale != 1.0 {
			fmt.Printf("Rank #%-2d : Pizza %-14s (Base %.2f € -> Final %.2f € | Eq. %dcm : %.2f €)\n",
				i+1, s.PizzaName, realBaseEuros, realFinalEuros, rd.Prefs.ReferenceSizeCm, normFinalEuros)
		} else {
			fmt.Printf("Rank #%-2d : Pizza %-14s (Base %.2f € -> Final %.2f €)\n",
				i+1, s.PizzaName, realBaseEuros, realFinalEuros)
		}
		fmt.Printf("   Score Efficiency : %.4f pts/€\n", s.Efficiency())
		fmt.Printf("   Actions          : %s\n", s.ActionsDesc)
		fmt.Printf("   Best Basket      : %s\n", basket)
		fmt.Printf("   Valid variants   : %d isomorphic combinations\n", s.TotalCombos)
		fmt.Println("--------------------------------------------------------------------------------")
	}
}
