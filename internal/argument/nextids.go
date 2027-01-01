// SPDX-FileCopyrightText: 2026 KeenWorks
// SPDX-License-Identifier: GPL-3.0-or-later

package argument

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const NextIDsMetadataKey = "cludia-next-ids"

var canonicalNumericIDPattern = regexp.MustCompile(`^(CP|P|L|C|J|E)([1-9][0-9]*)$`)

// NextIDs records the exact next numeric suffix in each focused namespace.
type NextIDs struct {
	P  int `json:"P"`
	L  int `json:"L"`
	C  int `json:"C"`
	CP int `json:"CP"`
	// Schema 2 renumber receipts retain J for the single inference counter.
	J       int `json:"J"`
	ergo    bool
	history map[string]string // explicit live J-to-E pairs, omitted from schema 2 counter objects
}

func DefaultNextIDs() NextIDs {
	return NextIDs{P: 1, L: 1, C: 1, CP: 1, J: 1, ergo: true}
}

func (ids NextIDs) inferencePrefix() string {
	if ids.ergo {
		return "E"
	}
	return "J"
}

func (ids NextIDs) MetadataValue() string {
	counters := fmt.Sprintf("P=%d;L=%d;C=%d;CP=%d;%s=%d", ids.P, ids.L, ids.C, ids.CP, ids.inferencePrefix(), ids.J)
	if len(ids.history) == 0 {
		return "v1;" + counters
	}
	pairs := make([]string, 0, len(ids.history))
	for _, from := range slices.Sorted(maps.Keys(ids.history)) {
		pairs = append(pairs, from+":"+ids.history[from])
	}
	return "v2;" + counters + ";renames=" + strings.Join(pairs, ",")
}

func ParseNextIDs(value string) (NextIDs, error) {
	parts := strings.Split(value, ";")
	result := NextIDs{}
	if len(parts) == 7 && parts[0] == "v2" {
		raw, ok := strings.CutPrefix(parts[6], "renames=")
		if !ok || raw == "" {
			return NextIDs{}, fmt.Errorf("%s v2 requires explicit inference renames", NextIDsMetadataKey)
		}
		result.history = make(map[string]string)
		for pair := range strings.SplitSeq(raw, ",") {
			from, to, ok := strings.Cut(pair, ":")
			if !ok || !isNumberedJ(from) || to != "E"+from[1:] || result.history[from] != "" {
				return NextIDs{}, fmt.Errorf("invalid or duplicate inference rename %q", pair)
			}
			n, err := strconv.Atoi(from[1:])
			if err != nil || n == int(^uint(0)>>1) {
				return NextIDs{}, fmt.Errorf("inference rename %q exceeds the supported numeric range", pair)
			}
			result.history[from] = to
		}
		parts = parts[:6]
	} else if len(parts) != 6 || parts[0] != "v1" {
		return NextIDs{}, fmt.Errorf("%s requires v1 counters or v2 E counters with inference renames", NextIDsMetadataKey)
	}
	seen := map[string]bool{}
	for _, part := range parts[1:] {
		name, raw, ok := strings.Cut(part, "=")
		if !ok || seen[name] || (len(raw) > 1 && raw[0] == '0') {
			return NextIDs{}, fmt.Errorf("%s contains invalid entry %q", NextIDsMetadataKey, part)
		}
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 {
			return NextIDs{}, fmt.Errorf("%s value %q must be a positive decimal integer", name, raw)
		}
		seen[name] = true
		switch name {
		case "P":
			result.P = value
		case "L":
			result.L = value
		case "C":
			result.C = value
		case "CP":
			result.CP = value
		case "J", "E":
			result.ergo = name == "E"
			result.J = value
		default:
			return NextIDs{}, fmt.Errorf("%s contains unknown namespace %q", NextIDsMetadataKey, name)
		}
	}
	if len(seen) != 5 || result.P == 0 || result.L == 0 || result.C == 0 || result.CP == 0 || result.J == 0 {
		return NextIDs{}, fmt.Errorf("%s must define P, L, C, CP, and one inference counter (J or E) exactly once", NextIDsMetadataKey)
	}
	if len(result.history) > 0 && !result.ergo {
		return NextIDs{}, fmt.Errorf("%s v2 requires an E counter", NextIDsMetadataKey)
	}
	return result, nil
}

// InspectNextIDs returns stored, observed, and safe effective allocator state.
func InspectNextIDs(doc *Document) (stored, observed, effective NextIDs, present bool, stale []string, err error) {
	return inspectNextIDs(doc, false)
}

// AnonymousSingleAllocator preserves ADR 0015 numbering. E labels were
// symbolic in J and metadata-free files, so they cannot move a legacy J ID.
func AnonymousSingleAllocator(doc *Document) (*IDAllocator, error) {
	_, _, next, _, _, err := inspectNextIDs(doc, true)
	if err != nil {
		return nil, err
	}
	return &IDAllocator{next: next}, nil
}

func inspectNextIDs(doc *Document, anonymous bool) (stored, observed, effective NextIDs, present bool, stale []string, err error) {
	stored = DefaultNextIDs()
	// Missing metadata means a historical file, even if it contains E labels.
	stored.ergo = false
	metadataCount := 0
	if doc != nil {
		for _, entry := range doc.Metadata {
			if entry.Key == NextIDsMetadataKey {
				metadataCount++
				stored, err = ParseNextIDs(entry.Value)
				if err != nil {
					return NextIDs{}, observed, NextIDs{}, true, nil, err
				}
			}
		}
	}
	if metadataCount > 1 {
		return NextIDs{}, observed, NextIDs{}, true, nil, fmt.Errorf("%s metadata appears more than once", NextIDsMetadataKey)
	}
	if len(stored.history) > 0 {
		if err := validateErgoHistory(doc, stored.history); err != nil {
			return stored, observed, effective, true, nil, err
		}
	}
	present = metadataCount == 1
	observed, err = observedNextIDs(doc, anonymous && !stored.ergo)
	if err != nil {
		return stored, NextIDs{}, NextIDs{}, present, nil, err
	}
	observed.ergo = stored.ergo
	effective = stored
	for _, namespace := range []string{"P", "L", "C", "CP", stored.inferencePrefix()} {
		if observed.value(namespace) > effective.value(namespace) {
			if present {
				stale = append(stale, namespace)
			}
			effective.set(namespace, observed.value(namespace))
		}
	}
	return stored, observed, effective, present, stale, nil
}

func observedNextIDs(doc *Document, legacyAnonymous bool) (NextIDs, error) {
	result := DefaultNextIDs()
	if doc == nil {
		return result, nil
	}
	observe := func(id string) error {
		match := canonicalNumericIDPattern.FindStringSubmatch(id)
		if match == nil || (legacyAnonymous && match[1] == "E") {
			return nil
		}
		value, err := strconv.Atoi(match[2])
		if err != nil || value == int(^uint(0)>>1) {
			// Oversized E names were valid symbolic IDs before Ergo.
			if match[1] == "E" {
				return nil
			}
			return fmt.Errorf("canonical id %q exceeds the supported numeric range", id)
		}
		next := value + 1
		if next > result.value(match[1]) {
			result.set(match[1], next)
		}
		return nil
	}
	for _, statement := range doc.Statements {
		if err := observe(statement.ID); err != nil {
			return NextIDs{}, err
		}
	}
	for _, junctor := range doc.Junctors {
		if err := observe(junctor.ID); err != nil {
			return NextIDs{}, err
		}
	}
	return result, nil
}

func (ids NextIDs) value(namespace string) int {
	switch namespace {
	case "P":
		return ids.P
	case "L":
		return ids.L
	case "C":
		return ids.C
	case "CP":
		return ids.CP
	case "J", "E":
		return ids.J
	default:
		return 0
	}
}

func (ids *NextIDs) set(namespace string, value int) {
	switch namespace {
	case "P":
		ids.P = value
	case "L":
		ids.L = value
	case "C":
		ids.C = value
	case "CP":
		ids.CP = value
	case "J", "E":
		ids.J = value
	}
}

func namespaceForRole(role Role) (string, bool) {
	switch role {
	case RolePremise:
		return "P", true
	case RoleLemma:
		return "L", true
	case RoleConclusion:
		return "C", true
	case RoleCounterpoint:
		return "CP", true
	default:
		return "", false
	}
}

func CanonicalStatementID(role Role, number int) (string, bool) {
	namespace, ok := namespaceForRole(role)
	if !ok || number < 1 {
		return "", false
	}
	return fmt.Sprintf("%s%d", namespace, number), true
}

func LegacyJunctorID(number int) string {
	return fmt.Sprintf("J%d", number)
}

// IDAllocationError is a stable focused-authoring failure.
type IDAllocationError struct {
	Code    string
	Message string
	Element string
}

func (e *IDAllocationError) Error() string { return e.Message }

// IDAllocator advances temporary next-ID state and persists it only on request.
type IDAllocator struct {
	next NextIDs
}

func NewIDAllocator(doc *Document) (*IDAllocator, error) {
	_, _, effective, _, _, err := InspectNextIDs(doc)
	if err != nil {
		return nil, err
	}
	return &IDAllocator{next: effective}, nil
}

func (a *IDAllocator) NextIDs() NextIDs { return a.next }

func (a *IDAllocator) Statement(role Role, requested string) (string, error) {
	namespace, ok := namespaceForRole(role)
	if !ok {
		return "", &IDAllocationError{Code: "statement_role_invalid", Message: fmt.Sprintf("role %q has no focused ID namespace", role), Element: requested}
	}
	return a.allocate(namespace, requested, "statement")
}

func (a *IDAllocator) Junctor(requested string) (string, error) {
	return a.allocate(a.next.inferencePrefix(), requested, "junctor")
}

func (a *IDAllocator) allocate(namespace, requested, elementType string) (string, error) {
	expected := fmt.Sprintf("%s%d", namespace, a.next.value(namespace))
	requested = strings.TrimSpace(requested)
	if requested == "" {
		requested = expected
	}
	if requested != expected {
		match := canonicalNumericIDPattern.FindStringSubmatch(requested)
		if match == nil || match[1] != namespace {
			return "", &IDAllocationError{
				Code:    fmt.Sprintf("%s_id_not_canonical", elementType),
				Message: fmt.Sprintf("focused %s IDs must use the %s namespace; expected %s", elementType, namespace, expected),
				Element: requested,
			}
		}
		return "", &IDAllocationError{
			Code:    "id_not_next",
			Message: fmt.Sprintf("requested id %s is not the exact next %s id; expected %s", requested, namespace, expected),
			Element: requested,
		}
	}
	if a.next.value(namespace) == int(^uint(0)>>1) {
		return "", &IDAllocationError{Code: "id_exhausted", Message: fmt.Sprintf("cannot advance beyond %s", expected), Element: expected}
	}
	a.next.set(namespace, a.next.value(namespace)+1)
	return requested, nil
}

func (a *IDAllocator) Persist(doc *Document) {
	SetNextIDs(doc, a.next)
}

func SetNextIDs(doc *Document, ids NextIDs) {
	for i := range doc.Metadata {
		if doc.Metadata[i].Key == NextIDsMetadataKey {
			doc.Metadata[i].Value = ids.MetadataValue()
			return
		}
	}
	doc.Metadata = append(doc.Metadata, Metadata{Key: NextIDsMetadataKey, Value: ids.MetadataValue()})
}

// EnsureNextIDs persists effective state before an ID-deleting mutation.
func EnsureNextIDs(doc *Document) error {
	allocator, err := NewIDAllocator(doc)
	if err != nil {
		return err
	}
	allocator.Persist(doc)
	return nil
}
