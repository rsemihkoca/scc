package tests

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
	"github.com/rsemihkoca/scc/scc-backend/dsl/llmschema"
	"github.com/rsemihkoca/scc/scc-backend/dsl/pipeline"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// Snapshots of what other systems depend on byte for byte: the schema the model writes against
// (its property order steers the model; a change costs an eval run) and the rule's wire form (its
// hash identifies an audience). A refactor must not change them; UPDATE_SNAPSHOTS=1 rewrites them
// when a change is intended.

var snapshotCatalog = catalog.CRM(catalog.Values{Cities: []string{"İstanbul", "Ankara"}, Countries: []string{"TR"}, Languages: []string{"tr"}})

// everyKind uses every condition kind and every member of every union.
const everyKind = `{"conditions":[
 {"kind":"attribute","field":"city","op":"in","values":["İstanbul"]},
 {"kind":"attribute","field":"country","op":"not_in","values":["DE"]},
 {"kind":"age","range":{"kind":"at_least","years":18}},
 {"kind":"age","range":{"kind":"at_most","years":65}},
 {"kind":"age","range":{"kind":"between","min":20,"max":70}},
 {"kind":"signed_up","window":{"kind":"ever"}},
 {"kind":"event","event":"page_view","category":"any","window":{"kind":"last_days","days":30},"times":{"kind":"at_least","count":2}},
 {"kind":"event","event":"cart_add","category":"makeup","window":{"kind":"calendar","period":"last_month"},"times":{"kind":"fewer_than","count":5}},
 {"kind":"event","event":"purchase","category":"any","window":{"kind":"between","from":"2026-01-01","to":"2026-06-30"},"times":{"kind":"never"}},
 {"kind":"spend","category":"any","window":{"kind":"ever"},"amount":{"kind":"more_than","value":100}},
 {"kind":"spend","category":"fragrance","window":{"kind":"ever"},"amount":{"kind":"at_least","value":200}},
 {"kind":"spend","category":"skin_care","window":{"kind":"ever"},"amount":{"kind":"less_than","value":9000}},
 {"kind":"spend","category":"hair_care","window":{"kind":"ever"},"amount":{"kind":"at_most","value":8000}}
],"channels":["sms"]}`

func snapshot(t *testing.T, file string, got []byte) {
	t.Helper()
	path := "testdata/" + file
	if os.Getenv("UPDATE_SNAPSHOTS") == "1" {
		require.NoError(t, os.WriteFile(path, got, 0o644))
		return
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err, "no snapshot yet: run with UPDATE_SNAPSHOTS=1")
	require.Equal(t, string(want), string(got), "%s changed", file)
}

func TestLLMSchemaSnapshot(t *testing.T) {
	b, err := json.MarshalIndent(llmschema.For(snapshotCatalog), "", " ")
	require.NoError(t, err)
	snapshot(t, "llmschema.json", b)
}

func TestWireFormSnapshot(t *testing.T) {
	// Decode (without the semantic checks, which this deliberately odd rule would fail) and write back.
	res, err := pipeline.Decoded([]byte(everyKind))
	require.NoError(t, err)
	b, err := json.MarshalIndent(rule.Wire(rule.Normalize(res)), "", " ")
	require.NoError(t, err)
	snapshot(t, "wire.json", append(b, []byte("\nhash "+rule.Hash(rule.Normalize(res)))...))
	_ = time.Now
}
