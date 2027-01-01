// SPDX-FileCopyrightText: 2027 KeenWorks
// SPDX-License-Identifier: GPL-3.0-or-later

package argument

import (
	"reflect"
	"testing"
)

func TestErgoConversionIsolatedAndRejectsShadowing(t *testing.T) {
	doc := &Document{
		Statements: []Statement{{ID: "P1", Slug: "E7"}, {ID: "L1"}, {ID: "CP1"}},
		Junctors:   []Junctor{{ID: "J7", Sources: []string{"P1"}, Target: "L1", Connector: ConnectorAND}},
		Defeats:    []Defeat{{From: "CP1", Scope: DefeatInference, JunctorID: "J7", AtTarget: "L1"}},
	}
	// Exercise the domain guard even though today's parser requires lowercase slugs.
	if _, _, err := ConvertErgo(doc); err == nil {
		t.Fatal("accepted occupied slug")
	}
	doc.Statements[0].Slug = "reading"
	before := doc.Clone()
	next, plan, err := ConvertErgo(doc)
	if err != nil {
		t.Fatal(err)
	}
	next.Junctors[0].Sources[0] = "changed"
	plan.Renames["J7"] = "changed"
	if !reflect.DeepEqual(doc, before) || next.Defeats[0].JunctorID != "E7" {
		t.Fatal(doc, next)
	}
	if value, _ := next.MetadataValue(NextIDsMetadataKey); value != "v2;P=2;L=2;C=1;CP=2;E=8;renames=J7:E7" {
		t.Fatal(value)
	}
}
