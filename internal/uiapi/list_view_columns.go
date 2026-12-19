package uiapi

import (
	"context"
	"errors"
	"net/http"


	"github.com/davidlondono/dcs-165-release-proof/internal/identity"
	"github.com/davidlondono/dcs-165-release-proof/internal/listprefs"
	"github.com/davidlondono/dcs-165-release-proof/internal/listviews"
)

func (h *Handler) listViewColumnDefaults(ctx context.Context, actor identity.Principal, workspace identity.WorkspaceID, list string) (map[string]bool, error) {
	switch list {

	case listviews.ListMembers:
		return map[string]bool{"id": false, "email": true, "role": true, "created_at": false}, nil

	default:
		return nil, listviews.ErrInvalidInput
	}
}

func (h *Handler) setListViewColumns(w http.ResponseWriter, r *http.Request) {
	actor, workspace, list, ok := h.listViewActor(w, r, true)
	if !ok {
		return
	}
	var input struct {
		Visible map[string]bool `json:"visible"`
		Order   []string        `json:"order"`
	}
	if !decodeListViewBody(w, r, &input) {
		return
	}
	defaults, err := h.listViewColumnDefaults(r.Context(), actor, workspace, list)
	if err != nil {
		h.listViewProblem(w, r, err)
		return
	}
	for key := range input.Visible {
		if _, ok := defaults[key]; !ok {
			h.listViewProblem(w, r, listviews.ErrInvalidInput)
			return
		}
	}
	if err := h.listViewPrefs.ApplyView(r.Context(), actor, workspace, list, input.Visible, input.Order, defaults); err != nil {
		if errors.Is(err, listprefs.ErrInvalidInput) {
			err = listviews.ErrInvalidInput
		}
		h.listViewProblem(w, r, err)
		return
	}
	h.listViewsContext(w, r, actor, workspace, list, http.StatusOK)
}
