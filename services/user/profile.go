package user

import (
	"context"

	"github.com/datvtph41107/bescom/models/db"
	user_model "github.com/datvtph41107/bescom/models/user"
	"github.com/datvtph41107/bescom/modules/util"
)

// GetPublicProfile accepts a username as typed by a visitor.
func GetPublicProfile(ctx context.Context, e db.Engine, username string) (*user_model.PublicProfile, error) {
	username = normalizeUsername(username)
	if !validUsername(username) {
		return nil, util.ErrNotExist
	}
	return user_model.GetPublicProfile(ctx, e, username)
}
