package identity

import (
	"errors"

	"github.com/davidlondono/dcs-165-release-proof/internal/platform/config"
)

var ErrWorkspaceCreationDisabled = errors.New("workspace creation is disabled in single-workspace mode")

func (s *Service) SetWorkspaceMode(mode config.WorkspaceMode) {
	s.singleWorkspace.Store(mode == config.WorkspaceModeSingle)
}

// WorkspaceCreationEnabled reports whether workspace creation is enabled.
func (s *Service) WorkspaceCreationEnabled() bool {
	return !s.singleWorkspace.Load()
}
