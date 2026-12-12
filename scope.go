package gothic

import "context"

type basePathKey struct{}

// WithBasePath returns a context that carries the mount base path. A host sets
// it so generated code can resolve framework URLs under a prefix.
func WithBasePath(ctx context.Context, base string) context.Context {
	if base == "" {
		return ctx
	}
	return context.WithValue(ctx, basePathKey{}, base)
}

// BasePath returns the mount base path from the context. It is empty for apps
// mounted at the root.
func BasePath(ctx context.Context) string {
	base, _ := ctx.Value(basePathKey{}).(string)
	return base
}
