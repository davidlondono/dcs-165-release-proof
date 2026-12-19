package listviews

import "github.com/davidlondono/dcs-165-release-proof/internal/usecases"

// BatchUseCases returns bounded batch wrappers for saved list view create,
// update, and delete.
func BatchUseCases(parents []*usecases.Descriptor) ([]*usecases.Descriptor, error) {
	return usecases.DefineBatchActionsForIDs(parents, []string{
		"list_view_create_v1",
		"list_view_update_v1",
		"list_view_delete_v1",
	})
}
