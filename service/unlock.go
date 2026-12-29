package service

import (
	"context"
	"database/sql"

	"github.com/A-pen-app/hire-sdk/models"
	"github.com/A-pen-app/hire-sdk/store"
	"github.com/A-pen-app/logging"
)

// Who sees past a stored lock, on the chat screen and the received-resume screen
// alike: the owner of the application always; otherwise a viewer the host app
// exempts, or a live subscription. The check is one "||" at each site; what has
// to be shared is unlocks below, which decides who is exempt, what counts as
// live and which way a failed lookup falls.

// LockExemption reports whether viewerID sees past a stored lock without a
// subscription. The host app decides who that is; the SDK knows no such viewers.
// A lookup that fails on the host's side should report false, so the stored
// status stands, as with subscribed.
type LockExemption func(ctx context.Context, viewerID string) bool

// Option configures NewChat and NewResume.
type Option func(*options)

type options struct {
	exempt LockExemption
}

// WithLockExemption sets the viewers the host app exempts from the lock.
func WithLockExemption(f LockExemption) Option {
	return func(o *options) {
		o.exempt = f
	}
}

func newOptions(opts []Option) options {
	var o options
	for _, apply := range opts {
		apply(&o)
	}
	return o
}

// unlocks reports whether viewerID sees past a lock on an application they do
// not own.
func (o options) unlocks(ctx context.Context, s store.Subscription, appID, viewerID string) bool {
	if o.exempt != nil && o.exempt(ctx, viewerID) {
		return true
	}
	return subscribed(ctx, s, appID, viewerID)
}

// subscribed reads a failed lookup as "not subscribed": the stored status
// stands, so the worst case is a lock a reload lifts.
func subscribed(ctx context.Context, s store.Subscription, appID, viewerID string) bool {
	sub, err := s.Get(ctx, appID, viewerID)
	if err != nil && err != sql.ErrNoRows {
		logging.Errorw(ctx, "failed to get subscription", "err", err, "appID", appID, "viewerID", viewerID)
		return false
	}
	return sub != nil && sub.Status.HasOneOf(models.SubscriptionSubscribed)
}
