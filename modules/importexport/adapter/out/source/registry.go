// Package source selects the parser of an export of another tool. The import use cases ask for a source by name and
// never import the parsers themselves.
package source

import (
	"io"

	"github.com/jhonsferg/corelog/modules/importexport/adapter/out/source/asana"
	"github.com/jhonsferg/corelog/modules/importexport/adapter/out/source/clickup"
	"github.com/jhonsferg/corelog/modules/importexport/adapter/out/source/jira"
	"github.com/jhonsferg/corelog/modules/importexport/adapter/out/source/linear"
	"github.com/jhonsferg/corelog/modules/importexport/adapter/out/source/trello"
	"github.com/jhonsferg/corelog/modules/importexport/domain"
	"github.com/jhonsferg/corelog/modules/importexport/domain/external"
)

// Registry parses the exports of the supported tools. Its zero value is ready to use.
type Registry struct{}

// Parse reads an export of the named source into the neutral model.
func (Registry) Parse(s external.Source, r io.Reader) (external.Workspace, error) {
	switch s {
	case external.SourceJira:
		return jira.Parse(r)
	case external.SourceTrello:
		return trello.Parse(r)
	case external.SourceLinear:
		return linear.Parse(r)
	case external.SourceAsana:
		return asana.Parse(r)
	case external.SourceClickUp:
		return clickup.Parse(r)
	}
	return external.Workspace{}, domain.ErrUnknownSource
}
