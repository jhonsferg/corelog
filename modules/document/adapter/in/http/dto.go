package http

import "github.com/jhonsferg/corelog/modules/document/domain"

// generateRequest is the JSON body of POST /documents. Unknown fields are rejected.
type generateRequest struct {
	TemplateID string     `json:"template_id"`
	Title      string     `json:"title"`
	Columns    []string   `json:"columns"`
	Rows       [][]string `json:"rows"`
}

// templateResponse is one entry of GET /documents/templates.
type templateResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Format      string `json:"format"`
	ContentType string `json:"content_type"`
}

func toTemplateResponse(info domain.TemplateInfo) templateResponse {
	return templateResponse{
		ID:          string(info.ID),
		Name:        info.Name,
		Format:      string(info.Format),
		ContentType: info.Format.ContentType(),
	}
}
