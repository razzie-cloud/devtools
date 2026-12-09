package gatewayidentity

import (
	"context"
)

// Check refreshes bounded discovery for the cached readiness monitor. It never
// makes a DNS lookup or provisions storage, and cannot extend expired keys.
func (v *Verifier) Check(ctx context.Context) error {
	if v == nil {
		return errIdentity
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	now := v.now()
	if !now.Before(v.expires) && !now.Before(v.retryAfter) {
		_ = v.refresh(ctx, now)
	}
	now = v.now()
	if !now.Before(v.expires) {
		return errIdentity
	}
	for _, key := range v.keys {
		if !now.Before(key.begin) && now.Before(key.end) {
			return nil
		}
	}
	return errIdentity
}
