package cli

import (
	"context"

	"github.com/jamesonstone/kit/v3/internal/projectprofile"
)

func lockProfileArtifactMutation(ctx context.Context, profile *projectprofile.Profile) (func(), error) {
	if profile == nil {
		return func() {}, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	release, err := profile.LockArtifacts(ctx)
	if err != nil {
		return nil, err
	}
	if err := guardProfileArtifacts(profile); err != nil {
		release()
		return nil, err
	}
	return release, nil
}
