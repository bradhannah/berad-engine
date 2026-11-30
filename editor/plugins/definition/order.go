package definition

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/bradhannah/berad-engine/editor/model"
)

// OrderEdit is the edit kind that sets the order a project's definitions
// are listed in where a map is painted (increment 72).
const OrderEdit = "definition.order.set"

// orderItem is what an edit to the order touches.
const orderItem = "order"

// ErrOrder reports an order that names a definition twice, or names none.
var ErrOrder = errors.New("an order lists each definition once")

// OrderArgs is the whole order: each definition by the name floors hold
// for it, first to last. One left out is listed after those named.
type OrderArgs struct {
	Listed []string `json:"listed"`
}

// SetOrder is the edit kind that sets the order definitions are listed in.
type SetOrder struct{}

// Name identifies the edit kind.
func (SetOrder) Name() string { return OrderEdit }

// Format names the document format the edit applies to.
func (SetOrder) Format() string { return OrderFormatName }

// Apply sets the order; its inverse restores the order there was.
func (SetOrder) Apply(document model.Document, args json.RawMessage) (model.Applied, error) {
	none := model.Applied{Inverse: nil, InverseEdit: "", Touched: nil, Covers: nil}
	target, ok := document.(*OrderDocument)
	if !ok {
		return none, fmt.Errorf("%w: %w: %s", model.ErrWrongDocument, ErrWrongDocument, document.Format())
	}
	var set OrderArgs
	if err := json.Unmarshal(args, &set); err != nil {
		return none, fmt.Errorf("%w: %w", model.ErrArgs, err)
	}
	seen := map[string]bool{}
	for _, name := range set.Listed {
		if name == "" || seen[name] {
			return none, fmt.Errorf("%w: %w: %q", model.ErrArgs, ErrOrder, name)
		}
		seen[name] = true
	}
	inverse, err := json.Marshal(OrderArgs{Listed: slices.Clone(target.Listed)})
	if err != nil {
		return none, fmt.Errorf("encode inverse: %w", err)
	}
	target.Listed = slices.Clone(set.Listed)

	return model.Applied{Inverse: inverse, InverseEdit: "", Touched: []string{orderItem}, Covers: nil}, nil
}

// Moved returns an order with one definition moved to the place of
// another, the rest keeping their order: every name of all, in order, with
// name taken out and put back where onto was.
func Moved(all []string, name, onto string) []string {
	from, target := slices.Index(all, name), slices.Index(all, onto)
	if from < 0 || target < 0 || from == target {
		return slices.Clone(all)
	}
	moved := slices.Delete(slices.Clone(all), from, from+1)

	return slices.Insert(moved, target, name)
}
