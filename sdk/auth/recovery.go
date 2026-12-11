package auth

import "context"

type recoveryKey struct{}

// WithRequestRecovery attaches an application-owned authentication policy to
// the signed API requests made by an operation. The policy may refresh the
// token and resend a request after an explicit authentication rejection.
func WithRequestRecovery(ctx context.Context, recovery func(send func() error) error) context.Context {
	return context.WithValue(ctx, recoveryKey{}, recovery)
}

// RecoverRequest invokes the policy around one request, or sends it directly
// when the caller did not attach a policy.
func RecoverRequest(ctx context.Context, send func() error) error {
	if recovery, ok := ctx.Value(recoveryKey{}).(func(func() error) error); ok {
		return recovery(send)
	}
	return send()
}
