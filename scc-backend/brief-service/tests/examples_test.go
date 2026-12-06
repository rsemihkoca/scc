package tests

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"scc/brief-service/audience"
	"scc/brief-service/brief"
	"scc/brief-service/campaign"
	"scc/brief-service/crm"
	"scc/brief-service/planner"
	"scc/brief-service/planning"
	"scc/brief-service/tests/testdb"
)

// The start screen's examples (scc-client/src/components/NewBrief.vue), as the README promises
// them without a key: every one runs from the brief to its messages and the four option buttons
// on the committed recordings (scc-docs/ai-recordings) and this CRM. A prompt change that is not
// recorded again breaks this test, not the reviewer's first click.
var examples = []string{
	"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
	"Ankara ve İzmir'deki 35 yaş ve üzeri kadınlara yeni serumu e-postayla duyur.",
	"Geçen ay parfüm satın alanlara yeni koleksiyonu tanıt.",
	"Send an SMS to customers in Germany who spent more than 3000 TL in the last 6 months.",
	"Sadık müşterilerimize yeni parfüm koleksiyonunu duyur.", // asks one question; every answer is recorded
}

var optionButtons = []string{"", "Make them shorter.", "Make them more urgent.", "Make them friendlier and warmer."}

func TestTheExamplesRunWithoutAKey(t *testing.T) {
	dir := os.Getenv("AI_RECORDINGS_DIR")
	if dir == "" {
		t.Fatal("AI_RECORDINGS_DIR is not set: run the tests with `make test`")
	}
	replay, err := planner.LoadReplay(dir)
	require.NoError(t, err)
	crmDB, _ := testdb.CRM(t)
	reader := crm.NewReader(crmDB)
	briefs := newStore(t)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	loc, _ := time.LoadLocation("Europe/Istanbul")
	model := planner.Planner{Model: replay}
	plans := &planning.Service{Briefs: briefs, Planner: model, Audience: audience.Service{Counter: reader}, Catalog: reader,
		TenantName: "L'Oréal", Location: loc, Clock: time.Now, Log: log}
	campaigns := &campaign.Service{Store: campaign.NewStore(briefs.DB()), Briefs: briefs, Audience: audience.Service{Counter: reader},
		CRM: reader, Names: crm.NewNames(testdb.CRMSender(t)), Planner: model, TenantName: "L'Oréal", Location: loc, Clock: time.Now, Log: log}
	ctx := context.Background()

	// messages runs the message step of a planned brief: written, then every option button.
	messages := func(name string, v planning.View) {
		require.Equal(t, brief.AudienceReady, v.Brief.Status, "%s: %s", name, v.Plan.Result)
		c, err := campaigns.Create(ctx, v.Brief.ID)
		require.NoError(t, err, name)
		_, err = campaigns.Generate(ctx, c.Campaign.ID, campaign.Stream{Text: func(string) {}, Retry: func([]string) {}})
		require.NoError(t, err, "%s: messages", name)
		for _, req := range optionButtons {
			_, err := campaigns.Alternatives(ctx, c.Campaign.ID, req)
			require.NoError(t, err, "%s: options %q", name, req)
		}
	}

	for _, text := range examples {
		v, err := plans.Create(ctx, text)
		require.NoError(t, err, text)
		if v.Brief.Status != brief.Clarifying {
			messages(text, v)
			continue
		}
		var outcome struct {
			Questions []struct {
				Options []json.RawMessage `json:"options"`
			} `json:"questions"`
		}
		require.NoError(t, json.Unmarshal(v.Plan.Result, &outcome))
		require.Len(t, outcome.Questions, 1, text)
		for i := range outcome.Questions[0].Options { // every answer the screen offers
			b, err := plans.Create(ctx, text)
			require.NoError(t, err)
			a, err := plans.Answer(ctx, b.Brief.ID, planning.AnswerRequest{PlanID: b.Plan.ID,
				Answers: []planning.AnswerInput{{Question: 0, Choice: planning.OptionChoice{Index: i}}}})
			require.NoError(t, err, "%s: answer %d", text, i)
			messages(text, a)
		}
	}
}
