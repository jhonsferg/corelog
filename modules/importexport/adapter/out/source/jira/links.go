package jira

import "github.com/jhonsferg/corelog/modules/importexport/domain/external"

// Walk states used by linkParents.
const (
	walkUnvisited = iota
	walkOnPath
	walkSettled
)

// linkParents removes the parent references that point at no issue of the export or that close a cycle, and
// reports each removal. An issue has at most one parent, so following the parents from each issue finds every cycle
// in linear time.
func linkParents(projects []external.Project, w *warnings) {
	index := map[string]*external.Issue{}
	var refs []string
	for pi := range projects {
		for ii := range projects[pi].Issues {
			is := &projects[pi].Issues[ii]
			index[is.Ref] = is
			refs = append(refs, is.Ref)
		}
	}
	state := make(map[string]int, len(refs))
	for _, start := range refs {
		var path []string
		cur := start
		for {
			if state[cur] == walkSettled {
				break
			}
			if state[cur] == walkOnPath {
				// cur is already on this walk, so the last issue of the path points back into it.
				last := index[path[len(path)-1]]
				w.addf("issue %s: parent link closes a cycle, link removed", last.Ref)
				last.ParentRef = ""
				break
			}
			state[cur] = walkOnPath
			path = append(path, cur)
			is := index[cur]
			if is.ParentRef == "" {
				break
			}
			if _, ok := index[is.ParentRef]; !ok {
				w.addf("issue %s: parent %s is not in the export, link removed", is.Ref, is.ParentRef)
				is.ParentRef = ""
				break
			}
			cur = is.ParentRef
		}
		for _, r := range path {
			state[r] = walkSettled
		}
	}
}
