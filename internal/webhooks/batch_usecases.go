package webhooks

import "github.com/davidlondono/dcs-165-release-proof/internal/usecases"

// BatchUseCases returns bounded batch wrappers for webhook create and delete.
// Secret rotation stays a single credential action.
func BatchUseCases(parents []*usecases.Descriptor) ([]*usecases.Descriptor, error) {
	return usecases.DefineBatchActionsForIDs(parents, []string{
		"webhook_create_v1",
		"webhook_delete_v1",
	})
}
