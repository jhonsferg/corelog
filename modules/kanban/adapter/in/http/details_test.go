package http_test

import (
	"testing"

	"github.com/google/uuid"
)

type cardDetail struct {
	DueDate      *string     `json:"due_date"`
	Done         bool        `json:"done"`
	LabelIDs     []uuid.UUID `json:"label_ids"`
	AssigneeIDs  []uuid.UUID `json:"assignee_ids"`
	Tasks        int         `json:"tasks"`
	TasksDone    int         `json:"tasks_done"`
	CommentCount int         `json:"comment_count"`
	Checklists   []struct {
		ID    uuid.UUID `json:"id"`
		Items []struct {
			Done bool `json:"done"`
		} `json:"items"`
	} `json:"checklists"`
	Comments []struct {
		AuthorName string `json:"author_name"`
		Body       string `json:"body"`
	} `json:"comments"`
}

func TestCardDetails(t *testing.T) {
	a := newAPI(t)
	org, otherOrg := a.organization(), a.organization()
	owner, editor, viewer := a.person(org, "member"), a.person(org, "member"), a.person(org, "member")
	outsider := a.person(otherOrg, "member")

	var board, list, card, label, checklist, task, comment item
	a.call(owner, org, "POST", "/boards", `{"name":"B"}`, 201, &board)
	base := "/boards/" + board.ID.String()
	a.call(owner, org, "PUT", base+"/members/"+editor.String(), `{"role":"editor"}`, 204, nil)
	a.call(owner, org, "POST", base+"/lists", `{"name":"L"}`, 201, &list)
	a.call(owner, org, "POST", "/lists/"+list.ID.String()+"/cards", `{"title":"t"}`, 201, &card)
	path := "/cards/" + card.ID.String()

	a.call(owner, org, "POST", base+"/labels", `{"name":" Urgente ","color":"red"}`, 201, &label)
	a.call(owner, org, "POST", base+"/labels", `{"name":"x","color":"gold"}`, 422, nil)
	a.call(viewer, org, "POST", base+"/labels", `{"name":"x","color":"red"}`, 403, nil)
	a.call(editor, org, "PATCH", "/labels/"+label.ID.String(), `{"name":"Hoy","color":"blue"}`, 200, nil)
	a.call(owner, org, "PUT", path+"/labels", `{"label_ids":["`+label.ID.String()+`","`+label.ID.String()+`"]}`, 204, nil)
	a.call(owner, org, "PUT", path+"/labels", `{"label_ids":["`+uuid.NewString()+`"]}`, 422, nil)

	a.call(owner, org, "PUT", path+"/assignees", `{"user_ids":["`+viewer.String()+`"]}`, 204, nil)
	a.call(owner, org, "PUT", path+"/assignees", `{"user_ids":["`+outsider.String()+`"]}`, 422, nil)

	a.call(owner, org, "PUT", path+"/due", `{"due_date":"2027-02-28","done":true}`, 204, nil)
	a.call(owner, org, "PUT", path+"/due", `{"due_date":"28/02/2027"}`, 422, nil)

	a.call(owner, org, "POST", path+"/checklists", `{"title":"Pasos"}`, 201, &checklist)
	items := "/checklists/" + checklist.ID.String() + "/items"
	a.call(owner, org, "POST", items, `{"text":"uno"}`, 201, &task)
	a.call(owner, org, "POST", items, `{"text":"dos"}`, 201, nil)
	a.call(editor, org, "PATCH", "/checklist-items/"+task.ID.String(), `{"done":true}`, 200, nil)
	a.call(viewer, org, "PATCH", "/checklist-items/"+task.ID.String(), `{"done":false}`, 403, nil)

	a.call(editor, org, "POST", path+"/comments", `{"body":"hola"}`, 201, &comment)
	a.call(viewer, org, "POST", path+"/comments", `{"body":"no"}`, 403, nil)
	commentPath := "/comments/" + comment.ID.String()
	a.call(owner, org, "PATCH", commentPath, `{"body":"ajeno"}`, 403, nil)
	a.call(editor, org, "PATCH", commentPath, `{"body":"editado"}`, 200, nil)

	var detail cardDetail
	a.call(viewer, org, "GET", path, "", 200, &detail)
	if detail.DueDate == nil || *detail.DueDate != "2027-02-28" || !detail.Done || len(detail.LabelIDs) != 1 || len(detail.AssigneeIDs) != 1 {
		t.Fatalf("card = %+v", detail)
	}
	if detail.Tasks != 2 || detail.TasksDone != 1 || detail.CommentCount != 1 || len(detail.Checklists[0].Items) != 2 || detail.Comments[0].Body != "editado" || detail.Comments[0].AuthorName == "" {
		t.Fatalf("card = %+v", detail)
	}

	// Nothing of this answers to someone outside the organization.
	for _, p := range []string{commentPath, "/labels/" + label.ID.String(), "/checklists/" + checklist.ID.String(), "/checklist-items/" + task.ID.String()} {
		a.call(outsider, org, "DELETE", p, "", 404, nil)
	}

	// The board owner may remove the comment of another person.
	a.call(owner, org, "DELETE", commentPath, "", 204, nil)
	a.call(owner, org, "DELETE", "/checklist-items/"+task.ID.String(), "", 204, nil)
	a.call(owner, org, "DELETE", "/checklists/"+checklist.ID.String(), "", 204, nil)
	a.call(owner, org, "DELETE", "/labels/"+label.ID.String(), "", 204, nil)
	a.call(owner, org, "PUT", path+"/due", `{"due_date":null,"done":false}`, 204, nil)
	a.call(owner, org, "GET", path, "", 200, &detail)
	if detail.DueDate != nil || detail.Tasks != 0 || detail.CommentCount != 0 || len(detail.LabelIDs) != 0 {
		t.Fatalf("card after cleanup = %+v", detail)
	}
}
