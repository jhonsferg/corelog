package http_test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/jhonsferg/corelog/platform/authtoken"
	"github.com/jhonsferg/corelog/platform/orgscope"
)

// send performs a request with any body and returns the recorded answer.
func (a *api) send(user, org uuid.UUID, method, path, contentType string, body []byte) *httptest.ResponseRecorder {
	a.t.Helper()
	token, err := authtoken.Generate(secret, time.Hour, user, "user")
	if err != nil {
		a.t.Fatal(err)
	}
	req := httptest.NewRequest(method, "/kanban"+path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set(orgscope.Header, org.String())
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	a.router.ServeHTTP(rec, req)
	return rec
}

func (a *api) upload(user, org, card uuid.UUID, name, content string, want int) uuid.UUID {
	a.t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", name)
	if err != nil {
		a.t.Fatal(err)
	}
	_, _ = part.Write([]byte(content))
	_ = form.Close()
	rec := a.send(user, org, http.MethodPost, "/cards/"+card.String()+"/attachments", form.FormDataContentType(), body.Bytes())
	if rec.Code != want {
		a.t.Fatalf("upload = %d, want %d: %s", rec.Code, want, rec.Body)
	}
	var out struct{ Data item }
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return out.Data.ID
}

func TestAttachmentsActivityTemplatesAndExport(t *testing.T) {
	a := newAPI(t)
	org := a.organization()
	owner, viewer, outsider := a.person(org, "member"), a.person(org, "member"), a.person(a.organization(), "member")

	var board, card item
	a.call(owner, org, "POST", "/boards", `{"name":"B","template":"tareas-equipo"}`, 201, &board)
	a.call(owner, org, "POST", "/boards", `{"name":"B","template":"nada"}`, 422, nil)
	base := "/boards/" + board.ID.String()
	a.call(owner, org, "GET", base, "", 200, &board)
	if len(board.Lists) != 3 || board.Lists[0].Name != "Por hacer" {
		t.Fatalf("template lists = %+v", board.Lists)
	}
	a.call(owner, org, "POST", "/lists/"+board.Lists[0].ID.String()+"/cards", `{"title":"t"}`, 201, &card)

	const content = "<html><script>alert(1)</script></html>"
	file := a.upload(owner, org, card.ID, `..\..\informe.html`, content, 201)
	a.upload(viewer, org, card.ID, "x.txt", "x", 403)
	a.upload(outsider, org, card.ID, "x.txt", "x", 404)
	a.upload(owner, org, card.ID, "vacio.txt", "", 422)

	rec := a.send(viewer, org, http.MethodGet, "/attachments/"+file.String(), "", nil)
	disposition := rec.Header().Get("Content-Disposition")
	if rec.Code != 200 || rec.Body.String() != content || !strings.HasPrefix(disposition, "attachment") ||
		!strings.Contains(disposition, "informe.html") || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("download = %d %q", rec.Code, disposition)
	}
	if rec := a.send(outsider, org, http.MethodGet, "/attachments/"+file.String(), "", nil); rec.Code != 404 {
		t.Fatalf("outsider download = %d", rec.Code)
	}

	a.call(owner, org, "POST", "/cards/"+card.ID.String()+"/move", `{"list_id":"`+board.Lists[1].ID.String()+`","after_id":null}`, 200, nil)
	var history []struct {
		Action string `json:"action"`
		Detail string `json:"detail"`
	}
	a.call(viewer, org, "GET", base+"/activity?card_id="+card.ID.String(), "", 200, &history)
	if len(history) != 3 || history[0].Action != "card.moved" || history[0].Detail != "En curso" || history[2].Action != "card.created" {
		t.Fatalf("history = %+v", history)
	}

	var checklist item
	a.call(owner, org, "POST", "/cards/"+card.ID.String()+"/checklists", `{"title":"Pasos"}`, 201, &checklist)
	a.call(owner, org, "POST", "/checklists/"+checklist.ID.String()+"/items", `{"text":"uno"}`, 201, nil)
	var doc struct {
		Format string `json:"format"`
		Lists  []struct {
			Cards []struct {
				Title      string `json:"title"`
				Checklists []struct {
					Items []struct{ Text string } `json:"items"`
				} `json:"checklists"`
			} `json:"cards"`
		} `json:"lists"`
	}
	a.call(viewer, org, "GET", base+"/export", "", 200, &doc)
	if doc.Format != "corelog.kanban.board" || doc.Lists[1].Cards[0].Checklists[0].Items[0].Text != "uno" {
		t.Fatalf("export = %+v", doc)
	}

	a.call(viewer, org, "DELETE", "/attachments/"+file.String(), "", 403, nil)
	a.call(owner, org, "DELETE", "/attachments/"+file.String(), "", 204, nil)
	a.call(owner, org, "DELETE", "/attachments/"+file.String(), "", 404, nil)
	second := a.upload(owner, org, card.ID, "nota.txt", "hola", 201)
	a.call(owner, org, "DELETE", base, "", 204, nil)
	if rec := a.send(owner, org, http.MethodGet, "/attachments/"+second.String(), "", nil); rec.Code != 404 {
		t.Fatalf("download after deleting the board = %d", rec.Code)
	}
}
