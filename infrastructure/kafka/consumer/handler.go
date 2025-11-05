package consumer

import "context"

// DomainHandlerFunc adalah adaptor agar fungsi biasa bisa dipakai sebagai DomainHandler.
type DomainHandlerFunc func(ctx context.Context, payload []byte, headers map[string]string) error

// Handle mengimplementasikan interface DomainHandler.
func (f DomainHandlerFunc) Handle(ctx context.Context, payload []byte, headers map[string]string) error {
	return f(ctx, payload, headers)
}
