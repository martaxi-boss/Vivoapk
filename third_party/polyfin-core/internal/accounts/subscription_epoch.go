package accounts

import "context"

type mediaEpochKey struct{}
type mediaEpoch struct {
	owner ID
	epoch int64
}

// WithSubscriptionMediaEpoch binds media work to its authorized subscription.
func WithSubscriptionMediaEpoch(ctx context.Context, owner ID, epoch int64) context.Context {
	return context.WithValue(ctx, mediaEpochKey{}, mediaEpoch{owner, epoch})
}

func SubscriptionMediaEpoch(ctx context.Context, owner ID) (int64, bool) {
	b, ok := ctx.Value(mediaEpochKey{}).(mediaEpoch)
	return b.epoch, ok && b.owner == owner
}
