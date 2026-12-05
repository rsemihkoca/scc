package validate

import (
	"slices"

	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
	"github.com/rsemihkoca/scc/scc-backend/dsl/issue"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// ValuesExistInData: an open field's values must exist in the tenant's data, so a misspelled or
// invented value ("Istanbul" for "İstanbul") is reported instead of silently matching nobody.
type ValuesExistInData struct{}

func (ValuesExistInData) Name() string       { return "attribute values exist in the tenant's data" }
func (ValuesExistInData) Stage() issue.Stage { return issue.StageSemantic }

func (ValuesExistInData) Validate(r rule.Rule, c catalog.Catalog) []issue.Issue {
	var out []issue.Issue
	each(r, func(i int, a rule.Attribute) {
		spec, ok := c.Fields[a.Field]
		if !ok || spec.Closed || len(spec.Values) == 0 {
			return // unknown fields fail in the schema stage; closed fields too
		}
		for _, v := range a.Values {
			if !slices.Contains(spec.Values, v) {
				out = append(out, issue.New(issue.StageSemantic, issue.UnknownValue, issue.At(i, "values"),
					"%s %q does not exist in the tenant's data", a.Field, v))
			}
		}
	})
	return out
}
