package trello

// board mirrors the parts of a Trello board JSON export that the parser reads. Other fields are ignored.
type board struct {
	Name        string       `json:"name"`
	Desc        string       `json:"desc"`
	Lists       []list       `json:"lists"`
	Cards       []card       `json:"cards"`
	Checklists  []checklist  `json:"checklists"`
	Members     []member     `json:"members"`
	Labels      []label      `json:"labels"`
	Actions     []action     `json:"actions"`
	Attachments []attachment `json:"attachments"`
}

type list struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Closed bool    `json:"closed"`
	Pos    float64 `json:"pos"`
}

type card struct {
	ID               string       `json:"id"`
	Name             string       `json:"name"`
	Desc             string       `json:"desc"`
	IDList           string       `json:"idList"`
	Closed           bool         `json:"closed"`
	Pos              float64      `json:"pos"`
	Due              string       `json:"due"`
	Start            string       `json:"start"`
	DateLastActivity string       `json:"dateLastActivity"`
	IDMembers        []string     `json:"idMembers"`
	IDLabels         []string     `json:"idLabels"`
	Labels           []label      `json:"labels"`
	Attachments      []attachment `json:"attachments"`
}

type label struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type checklist struct {
	IDCard     string      `json:"idCard"`
	Name       string      `json:"name"`
	CheckItems []checkItem `json:"checkItems"`
}

type checkItem struct {
	Name  string  `json:"name"`
	State string  `json:"state"`
	Pos   float64 `json:"pos"`
}

type member struct {
	ID       string `json:"id"`
	FullName string `json:"fullName"`
	Username string `json:"username"`
}

type action struct {
	Type            string  `json:"type"`
	Date            string  `json:"date"`
	IDMemberCreator string  `json:"idMemberCreator"`
	MemberCreator   *member `json:"memberCreator"`
	Data            struct {
		Text string `json:"text"`
		Card *struct {
			ID string `json:"id"`
		} `json:"card"`
	} `json:"data"`
}

type attachment struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	URL    string `json:"url"`
	IDCard string `json:"idCard"`
}
