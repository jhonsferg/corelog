// Package usecase holds the use cases of the document module.
package usecase

import (
	"fmt"

	"github.com/jhonsferg/corelog/modules/document/application/port"
	"github.com/jhonsferg/corelog/modules/document/domain"
	"github.com/jhonsferg/corelog/platform/apperror"
)

// defaultFileName is used when the title gives no usable file name.
const defaultFileName = "documento"

// Document is a generated file, ready to be streamed to the caller. Nothing is stored.
type Document struct {
	Name        string
	ContentType string
	Body        []byte
}

// Service generates documents from tables. It keeps no state between calls.
type Service struct {
	limits    domain.Limits
	renderers map[domain.Format]port.Renderer
}

// NewService builds the service. It panics when two renderers produce the same format, because that is a
// wiring error and not a runtime condition.
func NewService(limits domain.Limits, renderers ...port.Renderer) *Service {
	index := make(map[domain.Format]port.Renderer, len(renderers))
	for _, r := range renderers {
		if _, dup := index[r.Format()]; dup {
			panic(fmt.Sprintf("document: two renderers for format %s", r.Format()))
		}
		index[r.Format()] = r
	}
	return &Service{limits: limits, renderers: index}
}

// Limits returns the limits the service enforces.
func (s *Service) Limits() domain.Limits {
	return s.limits
}

// ListTemplates returns the catalogue.
func (s *Service) ListTemplates() []domain.TemplateInfo {
	return domain.Templates()
}

// Generate validates the table, renders it with the renderer of the template's format and names the file
// after the title.
func (s *Service) Generate(template domain.Template, table domain.Table) (Document, error) {
	info, ok := template.Info()
	if !ok {
		return Document{}, domain.Invalid("template_id", "no existe la plantilla")
	}
	if err := table.Validate(s.limits); err != nil {
		return Document{}, err
	}
	renderer, ok := s.renderers[info.Format]
	if !ok {
		return Document{}, apperror.New(apperror.KindInternal, "no hay generador para el formato "+string(info.Format))
	}
	body, err := renderer.Render(table)
	if err != nil {
		return Document{}, apperror.Wrap(apperror.KindInternal, "no se pudo generar el documento", err)
	}
	name := domain.SafeFileName(table.Title, defaultFileName) + "." + info.Format.Extension()
	return Document{Name: name, ContentType: info.Format.ContentType(), Body: body}, nil
}
