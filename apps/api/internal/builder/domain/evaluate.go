package domain

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

const (
	defaultCPUWatts  = 65
	motherboardWatts = 45
	ramWatts         = 10
	storageWatts     = 10
	caseWatts        = 10
	minSystemPSU     = 350
)

// Evaluate validates compatibility, wattage headroom, and availability across
// the selected build slots. pool contains candidate catalog components used to
// suggest in-stock compatible alternatives.
func Evaluate(selected map[Slot]Component, pool []Component) (Assessment, error) {
	for slot := range selected {
		if !ValidSlot(slot) {
			return Assessment{}, ErrInvalidSlot
		}
	}

	poolBySKU := make(map[string]Component, len(pool))
	for _, c := range pool {
		poolBySKU[c.SKU] = c
	}

	var (
		totalCents int64
		issues     []Issue
		allInStock = true
		complete   = true
	)

	validBySlot := make(map[Slot]Component, len(selected))

	for _, spec := range slotSpecs {
		comp, ok := selected[spec.Slot]
		if !ok {
			if spec.Required {
				complete = false
			}
			continue
		}
		if comp.PriceCents < 0 || comp.PriceCents > math.MaxInt64-totalCents {
			return Assessment{}, ErrOverflow
		}
		totalCents += comp.PriceCents

		if !spec.AllowsCategory(comp.Category) {
			if spec.Required {
				complete = false
			}
			issues = append(issues, Issue{
				Code:     CodeSlotCategoryMismatch,
				Severity: SeverityError,
				Slots:    []Slot{spec.Slot},
				Message: fmt.Sprintf(
					"%s pertenece a %q y no corresponde a la ranura %s.",
					comp.Name, comp.Category, spec.Slot,
				),
			})
			continue
		}
		validBySlot[spec.Slot] = comp

		if comp.AvailableQty <= 0 {
			allInStock = false
			issues = append(issues, outOfStockIssue(spec, comp, poolBySKU, pool))
		}
	}

	cpu, hasCPU := validBySlot[SlotCPU]
	mb, hasMB := validBySlot[SlotMotherboard]
	ram, hasRAM := validBySlot[SlotRAM]
	gpu, hasGPU := validBySlot[SlotGPU]
	_, hasStorage := validBySlot[SlotStorage]
	psu, hasPSU := validBySlot[SlotPSU]
	pcCase, hasCase := validBySlot[SlotCase]

	ramDDR := ""
	if hasRAM {
		ramDDR = extractDDR(ram.Specs["tipo"])
		if ramDDR == "" {
			ramDDR = extractDDR(ram.Specs["memoria"])
		}
	}

	if hasCPU && hasMB {
		cpuSocket := normalizeToken(cpu.Specs["socket"])
		mbSocket := normalizeToken(mb.Specs["socket"])
		if cpuSocket != "" && mbSocket != "" && cpuSocket != mbSocket {
			issues = append(issues, Issue{
				Code:     CodeSocketMismatch,
				Severity: SeverityError,
				Slots:    []Slot{SlotCPU, SlotMotherboard},
				Message: fmt.Sprintf(
					"El procesador %s usa socket %s, incompatible con la placa %s (socket %s).",
					cpu.Name, cpu.Specs["socket"], mb.Name, mb.Specs["socket"],
				),
				AlternativeSKUs: compatibleMotherboards(pool, cpuSocket, ramDDR, mb.SKU),
			})
		}
	}

	if hasRAM {
		switch {
		case hasMB:
			mbDDR := extractDDR(mb.Specs["memoria"])
			if ramDDR != "" && mbDDR != "" && ramDDR != mbDDR {
				issues = append(issues, Issue{
					Code:     CodeMemoryTypeMismatch,
					Severity: SeverityError,
					Slots:    []Slot{SlotRAM, SlotMotherboard},
					Message: fmt.Sprintf(
						"La memoria %s es %s, incompatible con la placa %s (%s).",
						ram.Name, ramDDR, mb.Name, mbDDR,
					),
					AlternativeSKUs: compatibleMotherboards(pool, normalizeToken(cpu.Specs["socket"]), ramDDR, mb.SKU),
				})
			}
		case hasCPU:
			cpuDDR := extractDDR(cpu.Specs["memoria"])
			if ramDDR != "" && cpuDDR != "" && ramDDR != cpuDDR {
				issues = append(issues, Issue{
					Code:     CodeMemoryTypeMismatch,
					Severity: SeverityError,
					Slots:    []Slot{SlotRAM, SlotCPU},
					Message: fmt.Sprintf(
						"La memoria %s es %s, incompatible con el procesador %s (%s).",
						ram.Name, ramDDR, cpu.Name, cpuDDR,
					),
				})
			}
		}
	}

	if hasMB && hasCase {
		mbForm := extractFormFactor(mb.Specs["formato"])
		supported := extractSupportedFormFactors(pcCase.Specs["placas_compatibles"])
		if mbForm != "" && len(supported) > 0 && !slices.Contains(supported, mbForm) {
			issues = append(issues, Issue{
				Code:     CodeFormFactorMismatch,
				Severity: SeverityError,
				Slots:    []Slot{SlotMotherboard, SlotCase},
				Message: fmt.Sprintf(
					"La placa %s tiene formato %s, no admitido por el gabinete %s (%s).",
					mb.Name, mb.Specs["formato"], pcCase.Name, pcCase.Specs["placas_compatibles"],
				),
			})
		}
	}

	estWatts := estimateWatts(hasCPU, cpu, hasMB, hasRAM, hasGPU, gpu, hasStorage, hasCase)
	recPSU := recommendPSUWatts(estWatts, hasGPU, gpu)
	selectedPSU := 0
	if hasPSU {
		selectedPSU = extractWatts(psu.Specs["potencia"])
		if selectedPSU > 0 && recPSU > 0 {
			switch {
			case selectedPSU < recPSU:
				issues = append(issues, Issue{
					Code:     CodePSUUnderpowered,
					Severity: SeverityError,
					Slots:    []Slot{SlotPSU},
					Message: fmt.Sprintf(
						"La fuente %s (%d W) es insuficiente para los %d W recomendados en esta configuración (consumo estimado: %d W).",
						psu.Name, selectedPSU, recPSU, estWatts,
					),
					AlternativeSKUs: compatiblePSUs(pool, recPSU, psu.SKU),
				})
			case selectedPSU < ceil50(recPSU*115/100):
				issues = append(issues, Issue{
					Code:     CodePSUTightHeadroom,
					Severity: SeverityWarning,
					Slots:    []Slot{SlotPSU},
					Message: fmt.Sprintf(
						"La fuente %s (%d W) cumple justo con los %d W recomendados; considera mayor holgura si planeas actualizar la GPU.",
						psu.Name, selectedPSU, recPSU,
					),
				})
			}
		}
	}

	compatible := true
	for _, issue := range issues {
		if issue.Severity == SeverityError {
			compatible = false
			break
		}
	}
	if issues == nil {
		issues = []Issue{}
	}

	return Assessment{
		Compatible:          compatible,
		CompleteCore:        complete,
		AllInStock:          allInStock,
		TotalCents:          totalCents,
		EstimatedWatts:      estWatts,
		RecommendedPSUWatts: recPSU,
		SelectedPSUWatts:    selectedPSU,
		Issues:              issues,
	}, nil
}

func outOfStockIssue(spec SlotSpec, comp Component, poolBySKU map[string]Component, pool []Component) Issue {
	var alts []string
	for _, sku := range comp.Alternatives {
		if alt, ok := poolBySKU[sku]; ok && alt.AvailableQty > 0 && spec.AllowsCategory(alt.Category) {
			alts = append(alts, sku)
		}
	}
	if len(alts) == 0 {
		for _, candidate := range pool {
			if candidate.SKU != comp.SKU && candidate.AvailableQty > 0 && spec.AllowsCategory(candidate.Category) {
				alts = append(alts, candidate.SKU)
			}
		}
		sort.Strings(alts)
		if len(alts) > 2 {
			alts = alts[:2]
		}
	}
	msg := fmt.Sprintf("%s no tiene stock disponible actualmente.", comp.Name)
	if comp.RestockETA != nil && *comp.RestockETA != "" {
		msg = fmt.Sprintf("%s no tiene stock disponible (reposición estimada: %s).", comp.Name, *comp.RestockETA)
	}
	return Issue{
		Code:            CodeOutOfStock,
		Severity:        SeverityWarning,
		Slots:           []Slot{spec.Slot},
		Message:         msg,
		AlternativeSKUs: alts,
	}
}

func compatibleMotherboards(pool []Component, wantSocket, wantDDR, excludeSKU string) []string {
	var skus []string
	for _, c := range pool {
		if c.SKU == excludeSKU || c.AvailableQty <= 0 || c.Category != "Placas madre" {
			continue
		}
		if wantSocket != "" && normalizeToken(c.Specs["socket"]) != wantSocket {
			continue
		}
		if wantDDR != "" && extractDDR(c.Specs["memoria"]) != wantDDR {
			continue
		}
		skus = append(skus, c.SKU)
	}
	sort.Strings(skus)
	return skus
}

func compatiblePSUs(pool []Component, minWatts int, excludeSKU string) []string {
	type match struct {
		sku   string
		watts int
	}
	var matches []match
	for _, c := range pool {
		if c.SKU == excludeSKU || c.AvailableQty <= 0 || c.Category != "Fuentes" {
			continue
		}
		w := extractWatts(c.Specs["potencia"])
		if w >= minWatts {
			matches = append(matches, match{sku: c.SKU, watts: w})
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].watts != matches[j].watts {
			return matches[i].watts < matches[j].watts
		}
		return matches[i].sku < matches[j].sku
	})
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, m.sku)
	}
	return out
}

func estimateWatts(hasCPU bool, cpu Component, hasMB, hasRAM, hasGPU bool, gpu Component, hasStorage, hasCase bool) int {
	watts := 0
	if hasCPU {
		w := firstWatts(cpu.Specs, "tdp", "consumo_tdp", "consumo")
		if w <= 0 {
			w = defaultCPUWatts
		}
		watts += w
	}
	if hasGPU {
		watts += firstWatts(gpu.Specs, "consumo", "tdp", "consumo_tdp")
	}
	if hasMB {
		watts += motherboardWatts
	}
	if hasRAM {
		watts += ramWatts
	}
	if hasStorage {
		watts += storageWatts
	}
	if hasCase {
		watts += caseWatts
	}
	return watts
}

func recommendPSUWatts(estWatts int, hasGPU bool, gpu Component) int {
	if estWatts == 0 {
		return 0
	}
	rec := max(ceil50((estWatts*14)/10), minSystemPSU)
	if hasGPU {
		rec = max(rec, firstWatts(gpu.Specs, "psu_recomendada", "fuente_recomendada"))
	}
	return rec
}

func firstWatts(specs map[string]string, keys ...string) int {
	for _, key := range keys {
		if w := extractWatts(specs[key]); w > 0 {
			return w
		}
	}
	return 0
}

func ceil50(w int) int {
	if w <= 0 {
		return 0
	}
	rem := w % 50
	if rem == 0 {
		return w
	}
	return w + (50 - rem)
}

func normalizeToken(raw string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(raw)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func extractDDR(raw string) string {
	upper := strings.ToUpper(raw)
	for _, gen := range []string{"DDR5", "DDR4", "DDR3"} {
		if strings.Contains(upper, gen) {
			return gen
		}
	}
	return ""
}

func extractWatts(raw string) int {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0
	}
	start := -1
	for i := range len(s) {
		if s[i] >= '0' && s[i] <= '9' {
			if start == -1 {
				start = i
			}
			continue
		}
		if start != -1 {
			v, err := strconv.Atoi(s[start:i])
			if err == nil && v > 0 {
				return v
			}
			start = -1
		}
	}
	if start != -1 {
		v, err := strconv.Atoi(s[start:])
		if err == nil && v > 0 {
			return v
		}
	}
	return 0
}

func extractFormFactor(raw string) string {
	norm := strings.ToUpper(strings.TrimSpace(raw))
	switch {
	case strings.Contains(norm, "E-ATX") || strings.Contains(norm, "EATX"):
		return "E-ATX"
	case strings.Contains(norm, "MICRO-ATX") || strings.Contains(norm, "MICRO ATX") || strings.Contains(norm, "MATX"):
		return "MICRO-ATX"
	case strings.Contains(norm, "MINI-ITX") || strings.Contains(norm, "MINI ITX") || strings.Contains(norm, "ITX"):
		return "MINI-ITX"
	case strings.Contains(norm, "ATX"):
		return "ATX"
	default:
		return ""
	}
}

func extractSupportedFormFactors(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == '/' || r == ',' || r == ';' || r == '|'
	})
	var out []string
	for _, part := range parts {
		if ff := extractFormFactor(part); ff != "" && !slices.Contains(out, ff) {
			out = append(out, ff)
		}
	}
	return out
}
