package main

import (
	"context"
	"log"
	"time"

	"github.com/datvtph41107/bescom/db"
	db "github.com/datvtph41107/bescom/db/sqlc"
)

// Authentication and authorization queries enforce expiry even when cleanup stops.
func runRetentionCleanup(ctx context.Context, store db.Store, timeout time.Duration) {
	cleanup := []struct {
		name string
		run  func(context.Context) (int64, error)
	}{
		{"PurgeSecurityEvents", store.PurgeSecurityEvents},
		{"PurgeTeamInvitations", store.PurgeTeamInvitations},
		{"PurgeAccountDeletionGuards", store.PurgeAccountDeletionGuards},
		{"PurgeEmailVerifications", store.PurgeEmailVerifications},
		{"PurgeGoogleOAuthRequests", store.PurgeGoogleOAuthRequests},
		{"PurgePasswordResetLinks", store.PurgePasswordResetLinks},
		{"PurgeReauthenticationProofs", store.PurgeReauthenticationProofs},
		{"PurgeEmailChangeRequests", store.PurgeEmailChangeRequests},
		{"PurgeAuthRateLimits", store.PurgeAuthRateLimits},
		{"PurgeSignInBrowsers", store.PurgeSignInBrowsers},
		{"PurgeSessions", store.PurgeSessions},
	}
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		var removed int64
		for _, op := range cleanup {
			if ctx.Err() != nil {
				return
			}
			queryCtx, cancel := context.WithTimeout(ctx, timeout)
			n, err := op.run(queryCtx)
			cancel()
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				log.Printf("retention cleanup operation=%s failed: %v", op.name, database.SafeError(err))
				continue
			}
			removed += n
		}
		if removed > 0 {
			log.Printf("retention cleanup removed=%d", removed)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
