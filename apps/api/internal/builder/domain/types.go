// Package domain implements pure PC-build compatibility and wattage rules
// with zero infrastructure, transport, or serialization dependencies.
package domain

import (
	"errors"
	"slices"
)

// Slot identifies one assignable position in a PC build configuration.
type Slot string

const (
	SlotCPU         Slot = "cpu"
	SlotMotherboard Slot = "motherboard"
	SlotRAM         Slot = "ram"
	SlotGPU         Slot = "gpu"
	SlotStorage     Slot = "storage"
	SlotPSU         Slot = "psu"
	SlotCase        Slot = "case"
	SlotMonitor     Slot = "monitor"
	SlotAudio       Slot = "audio"
	SlotPeripheral  Slot = "peripheral"
)

// MaxSlots is the fixed number of distinct builder slots.
const MaxSlots = 10

// Severity indicates whether an issue blocks checkout/cart-batch or is advisory.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

// IssueCode identifies a deterministic domain compatibility or stock finding.
type IssueCode string

const (
	CodeSlotCategoryMismatch IssueCode = "SLOT_CATEGORY_MISMATCH"
	CodeSocketMismatch       IssueCode = "SOCKET_MISMATCH"
	CodeMemoryTypeMismatch   IssueCode = "MEMORY_TYPE_MISMATCH"
	CodeFormFactorMismatch   IssueCode = "FORM_FACTOR_MISMATCH"
	CodePSUUnderpowered      IssueCode = "PSU_UNDERPOWERED"
	CodePSUTightHeadroom     IssueCode = "PSU_TIGHT_HEADROOM"
	CodeOutOfStock           IssueCode = "OUT_OF_STOCK"
)

var (
	// ErrInvalidSlot is returned when a selection references an unknown slot.
	ErrInvalidSlot = errors.New("builder: invalid slot")
	// ErrOverflow is returned when the sum of component prices overflows int64.
	ErrOverflow = errors.New("builder: price total overflow")
)

// SlotSpec describes a builder slot's requirements and allowed catalog categories.
type SlotSpec struct {
	Slot       Slot
	Required   bool
	Categories []string
}

var slotSpecs = []SlotSpec{
	{Slot: SlotCPU, Required: true, Categories: []string{"Procesadores"}},
	{Slot: SlotMotherboard, Required: true, Categories: []string{"Placas madre"}},
	{Slot: SlotRAM, Required: true, Categories: []string{"Memorias"}},
	{Slot: SlotGPU, Required: false, Categories: []string{"Tarjetas gráficas"}},
	{Slot: SlotStorage, Required: true, Categories: []string{"Almacenamiento"}},
	{Slot: SlotPSU, Required: true, Categories: []string{"Fuentes"}},
	{Slot: SlotCase, Required: true, Categories: []string{"Gabinetes"}},
	{Slot: SlotMonitor, Required: false, Categories: []string{"Monitores"}}, //nolint:misspell // Spanish catalog category name
	{Slot: SlotAudio, Required: false, Categories: []string{"Audio y headsets"}},
	{Slot: SlotPeripheral, Required: false, Categories: []string{"Periféricos", "Gadgets y accesorios"}},
}

// OrderedSlots returns a defensive copy of all builder slots in display order.
func OrderedSlots() []SlotSpec {
	out := make([]SlotSpec, len(slotSpecs))
	for i, s := range slotSpecs {
		cats := make([]string, len(s.Categories))
		copy(cats, s.Categories)
		out[i] = SlotSpec{Slot: s.Slot, Required: s.Required, Categories: cats}
	}
	return out
}

// SlotDefinition returns the metadata for a known slot.
func SlotDefinition(slot Slot) (SlotSpec, bool) {
	for _, s := range slotSpecs {
		if s.Slot == slot {
			cats := make([]string, len(s.Categories))
			copy(cats, s.Categories)
			return SlotSpec{Slot: s.Slot, Required: s.Required, Categories: cats}, true
		}
	}
	return SlotSpec{}, false
}

// ValidSlot reports whether slot is one of the recognized builder slots.
func ValidSlot(slot Slot) bool {
	_, ok := SlotDefinition(slot)
	return ok
}

// AllowsCategory reports whether a catalog category is permitted for this slot.
func (s SlotSpec) AllowsCategory(category string) bool {
	return slices.Contains(s.Categories, category)
}

// Component is the pure domain view of a catalog product used during build evaluation.
type Component struct {
	SKU          string
	Name         string
	Brand        string
	Category     string
	PriceCents   int64
	AvailableQty int
	RestockETA   *string
	Alternatives []string
	Specs        map[string]string
}

// Issue captures a single compatibility error or stock/headroom warning.
type Issue struct {
	Code            IssueCode
	Severity        Severity
	Slots           []Slot
	Message         string
	AlternativeSKUs []string
}

// Assessment is the authoritative domain output of evaluating a PC build.
type Assessment struct {
	Compatible          bool
	CompleteCore        bool
	AllInStock          bool
	TotalCents          int64
	EstimatedWatts      int
	RecommendedPSUWatts int
	SelectedPSUWatts    int
	Issues              []Issue
}
