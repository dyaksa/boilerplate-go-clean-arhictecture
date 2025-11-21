package consumer

import "context"

type DomainHandlerFunc func(ctx context.Context, payload []byte, headers map[string]string) error

func (f DomainHandlerFunc) Handle(ctx context.Context, payload []byte, headers map[string]string) error {
	return f(ctx, payload, headers)
}
