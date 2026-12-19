package uiapi

import (

	"net/http"


	"github.com/davidlondono/dcs-165-release-proof/internal/identity"
	"github.com/davidlondono/dcs-165-release-proof/internal/listviews"
)

// A view must be loadable by its owning list. Reuse that list's parser so
// saved filters obey the same rules as a direct list request.
func (h *Handler) validListViewQuery(w http.ResponseWriter, r *http.Request, actor identity.Principal, workspace identity.WorkspaceID, list, query string) bool {
	request := r.Clone(r.Context())
	uri := *r.URL
	uri.RawQuery = query
	request.URL = &uri
	switch list {

	case listviews.ListMembers:
		_, _, _, _, _, _, ok := parseMembersQuery(w, request)
		return ok

	default:
		h.listViewProblem(w, r, listviews.ErrInvalidInput)
		return false
	}
}
