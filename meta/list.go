package metamodel

import (
	"time"

	"go.proteos.ai/model/common"
	datamodel "go.proteos.ai/model/data"
)

// SelectionMode controls a list's row-selection affordance:
//
//   - on_demand (default): a Select toggle in the toolbar reveals the
//     checkboxes. Reading is the common visit, so nothing is shown until the
//     user says they want to act.
//   - always:              checkboxes are showing from the start — for lists
//     whose whole point is picking rows and running an action.
//   - off:                 rows can never be checked, even when the list
//     carries actions. The escape hatch for a list that must stay read-only.
type SelectionMode string

const (
	SelectionModeOnDemand SelectionMode = "on_demand"
	SelectionModeAlways   SelectionMode = "always"
	SelectionModeOff      SelectionMode = "off"
)

// SupportedSelectionModes is the accepted set; empty normalizes to on_demand.
var SupportedSelectionModes = []SelectionMode{
	SelectionModeOnDemand,
	SelectionModeAlways,
	SelectionModeOff,
}

// Normalized returns the mode with the empty value defaulting to on_demand,
// so lists persisted before the field existed keep working.
func (mode SelectionMode) Normalized() SelectionMode {
	if mode == "" {
		return SelectionModeOnDemand
	}
	return mode
}

func (SelectionMode) Enum() []interface{} {
	out := make([]interface{}, len(SupportedSelectionModes))
	for i, mode := range SupportedSelectionModes {
		out[i] = mode
	}
	return out
}

// SuggestionsMode controls whether a list shows what open record drafts would
// write to its rows (the suggestions overlay):
//
//   - off (default):  the list never offers suggestions. Suggestions are an
//     opt-in per list, so they do not appear on every table of the platform.
//   - on_demand:      a Suggestions toggle shows in the toolbar while the
//     visible rows have suggestions; the overlay starts switched off.
//   - always:         the overlay is on from the start — for lists whose
//     whole point is reviewing suggestions.
type SuggestionsMode string

const (
	SuggestionsModeOff      SuggestionsMode = "off"
	SuggestionsModeOnDemand SuggestionsMode = "on_demand"
	SuggestionsModeAlways   SuggestionsMode = "always"
)

// SupportedSuggestionsModes is the accepted set; empty normalizes to off.
var SupportedSuggestionsModes = []SuggestionsMode{
	SuggestionsModeOff,
	SuggestionsModeOnDemand,
	SuggestionsModeAlways,
}

// Normalized returns the mode with the empty value defaulting to off, so
// lists persisted before the field existed show no suggestions.
func (mode SuggestionsMode) Normalized() SuggestionsMode {
	if mode == "" {
		return SuggestionsModeOff
	}
	return mode
}

func (SuggestionsMode) Enum() []interface{} {
	out := make([]interface{}, len(SupportedSuggestionsModes))
	for i, mode := range SupportedSuggestionsModes {
		out[i] = mode
	}
	return out
}

// ListLayout is how a list presents its records:
//
//   - table (default): one row per record, one column per list column.
//   - board:           one card per record, in columns that are the values of
//     one enum attribute (see ListBoard). Dragging a card to another column
//     writes that attribute.
//
// The list's columns, sorting and filters mean the same in both: columns are
// the table's columns and the card's rows, sorting orders rows and the cards
// inside a board column.
type ListLayout string

const (
	ListLayoutTable ListLayout = "table"
	ListLayoutBoard ListLayout = "board"
)

// SupportedListLayouts is the accepted set; empty normalizes to table.
var SupportedListLayouts = []ListLayout{
	ListLayoutTable,
	ListLayoutBoard,
}

// Normalized returns the layout with the empty value defaulting to table, so
// lists persisted before the field existed stay tables.
func (layout ListLayout) Normalized() ListLayout {
	if layout == "" {
		return ListLayoutTable
	}
	return layout
}

func (ListLayout) Enum() []interface{} {
	out := make([]interface{}, len(SupportedListLayouts))
	for i, layout := range SupportedListLayouts {
		out[i] = layout
	}
	return out
}

// ListBoard configures the board layout. It is kept while the list is shown
// as a table, so switching back to the board restores its grouping.
type ListBoard struct {
	// GroupBy names the attribute whose values are the board's columns: a
	// top-level, single-value enum attribute of the list's entity. The columns
	// follow the enum's own value order.
	GroupBy string `json:"group_by"`
	// HiddenGroups are values of the GroupBy enum whose columns are not shown.
	HiddenGroups []string `json:"hidden_groups,omitempty"`
	// Time puts a date of the record at the top right of every card, as its
	// distance from now, and says when that date is old enough to warn.
	Time *ListBoardTime `json:"time,omitempty"`
	// Value puts a number of the record at the bottom right of every card;
	// every column shows its sum.
	Value *ListBoardValue `json:"value,omitempty"`
	// Card replaces what a card shows with a component. Nil: the default
	// layout, the list's columns as the card's rows.
	Card *ListBoardCard `json:"card,omitempty"`
}

// ListBoardCard names the component a board renders inside every card, in
// place of the default layout. The card itself stays the board's: its box,
// dragging, opening the record and the move menu. The component runs in the
// app's own document (ComponentRuntimeEmbedded), a frame per card being far
// too heavy, so it must be one the org or the platform manages; where it
// cannot be shown the card falls back to the default layout.
type ListBoardCard struct {
	// ComponentSlug names the component. It need not exist yet: a module
	// deploys its lists before its components.
	ComponentSlug string `json:"component_slug"`
	// Props are handed to the component. String values are Liquid templates
	// rendered against the card's record ({{ record.name }}), like the props
	// of a component on a page.
	Props map[string]any `json:"props,omitempty"`
}

// MaxListBoardWarnAfterDays bounds a board's warning limits: ten years.
const MaxListBoardWarnAfterDays = 3650

// ListBoardTime is the date a board's cards show and the limits past which
// it warns. A card warns when its date is MORE than its column's limit in
// days in the past; a date ahead never warns.
type ListBoardTime struct {
	// Attribute names a top-level datetime attribute of the list's entity
	// with format date-time or date. The platform's created_at and updated_at
	// qualify.
	Attribute string `json:"attribute"`
	// WarnAfterDays is the limit of every column that names none of its own.
	// Nil: such a column never warns.
	WarnAfterDays *int `json:"warn_after_days,omitempty"`
	// WarnAfterDaysByGroup gives columns their own limit, keyed by the value
	// of the GroupBy enum. An entry replaces WarnAfterDays for that column; a
	// nil entry (JSON null) is a column that never warns.
	WarnAfterDaysByGroup map[string]*int `json:"warn_after_days_by_group,omitempty"`
}

// ListBoardValue is the number a board's cards show and its columns sum.
type ListBoardValue struct {
	// Attribute names a top-level currency, number or integer attribute of
	// the list's entity.
	Attribute string `json:"attribute"`
}

type List struct {
	Slug       string   `json:"slug"`
	OrgId      string   `json:"org_id" sortable:""`
	ModuleSlug string   `json:"module_slug" sortable:""`
	EntitySlug string   `json:"entity_slug"`
	Name       string   `json:"name"`
	Columns    []Column `json:"columns"`
	// Actions are the list's toolbar buttons, the same shape a page carries.
	// They act on the rows SELECTED in the list, so an `action` button names
	// an `entity_batch` action (invoked once with every selected record id)
	// and a `workflow` button starts one run for the selection. Prefill
	// templates resolve against the list scope {selection, entity, user}.
	Actions []PageAction `json:"actions"`
	// SelectionMode decides whether the list's rows can be checked, and
	// whether the checkboxes are showing from the start. Empty normalizes to
	// SelectionModeOnDemand.
	SelectionMode SelectionMode `json:"selection_mode,omitempty"`
	// SuggestionsMode decides whether the list offers the suggestions
	// overlay, and whether it is on from the start. Empty normalizes to
	// SuggestionsModeOff.
	SuggestionsMode SuggestionsMode `json:"suggestions_mode,omitempty"`
	// SuggestionsSourceTypes keeps the overlay to drafts of these source
	// types (not_set: drafts without one). Empty shows every draft.
	SuggestionsSourceTypes []datamodel.RecordDraftSourceType `json:"suggestions_source_types,omitempty"`
	// Layout decides whether the list opens as a table or a board. Empty
	// normalizes to ListLayoutTable.
	Layout ListLayout `json:"layout,omitempty"`
	// Board configures the board layout; required while Layout is board.
	Board     *ListBoard           `json:"board,omitempty"`
	Sorting   []SortConfig         `json:"sorting"`
	Filters   []common.FilterGroup `json:"filters"`
	CreatedAt time.Time            `json:"created_at"`
	UpdatedAt time.Time            `json:"updated_at"`
	CreatedBy common.UserRef       `json:"created_by"`
	UpdatedBy common.UserRef       `json:"updated_by"`
}

type Column struct {
	// Attribute names what the column shows — an attribute name or a dot
	// path, told apart by the type of the first segment:
	//
	//   name                 an attribute on the list's own entity
	//   address.city         a leaf inside one of its object attributes
	//   company_id.name      a field of the RELATED record, reached
	//                        through a relation attribute (the first
	//                        segment is the FK)
	//
	// A bare object attribute is not a valid column — it carries no value
	// of its own, only leaves. Sorting follows the same grammar minus the
	// relation hop: an attribute or an object path can be ordered by, a
	// related field cannot (it would need a join). See
	// dbutils.SQLSorting.ToOrderByClause.
	Attribute string `json:"attribute"`
	Label     string `json:"label"`
	Width     int    `json:"width"`
	// ExtensionKey is the server-stamped back-reference to the list extension
	// that contributes this column to its host list (see ListExtension). Set
	// only when the host's column list is materialized; any client-supplied
	// value is stripped and re-derived from the extension rows. Empty for the
	// list's own columns.
	ExtensionKey string `json:"extension_key,omitempty"`
}

type SortConfig struct {
	// Attribute is an attribute name or an object path ("address.city").
	// Relation paths are not sortable — ordering by a related field would
	// need a join the records query does not do.
	Attribute string               `json:"attribute"`
	Direction common.SortDirection `json:"direction"`
}
