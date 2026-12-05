// Package dsl is the audience rule language (DECISIONS D04, D12). It only describes and reads
// audiences: a rule can only ever become a SELECT.
//
// Where each responsibility lives:
//
//	rule/       the model: Rule, the closed set of Condition kinds, Visitor
//	catalog/    what one tenant's data contains (fields, values, events, categories)
//	issue/      Stage, Code, Issue, InvalidError: how problems are reported
//	validate/   one Validator per check, each assigned to a stage (Specification pattern)
//	compile/    a Visitor that turns each condition into a typed jet expression
//	pipeline/   the stages in order (Chain of Responsibility): decode, schema, semantic, normalize, compile
//	llmschema/  the JSON Schema the LLM's structured output must follow, built from the catalog
//	crm/table/  generated jet table types (make dsl-gen); the schema's source is scc-db/crm
package dsl
