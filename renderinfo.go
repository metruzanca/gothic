package gothic

import "context"

// AppRenderInfo carries the app model and module URL to the root view during
// rendering. Plain Go views use it to write the hydration state and module
// script around their root element.
type AppRenderInfo struct {
	Model     any
	ModuleURL string
}

type appRenderInfoKey struct{}

// WithAppRenderInfo attaches app render metadata to ctx.
func WithAppRenderInfo(ctx context.Context, info AppRenderInfo) context.Context {
	return context.WithValue(ctx, appRenderInfoKey{}, info)
}

// AppRenderInfoFromContext returns the app render metadata carried by ctx.
func AppRenderInfoFromContext(ctx context.Context) (AppRenderInfo, bool) {
	info, ok := ctx.Value(appRenderInfoKey{}).(AppRenderInfo)
	return info, ok
}

var appModule string

// RegisterAppModule records the logical URL of the application module. Plain
// Go view packages call it from generated init code so the root view can emit
// its module script tag.
func RegisterAppModule(logicalURL string) {
	appModule = logicalURL
}

// AppModule returns the registered logical app module URL.
func AppModule() string {
	return appModule
}

// Event is the browser event passed to handler closures in plain Go views.
// The server never calls handler closures.
type Event struct{}

// TargetValue returns the current value of the event target input.
func (Event) TargetValue() string { return "" }

// TargetChecked returns the checked state of the event target input.
func (Event) TargetChecked() bool { return false }

// Key returns the key of a keyboard event.
func (Event) Key() string { return "" }

// TargetScrollTop returns the scroll position of the event target.
func (Event) TargetScrollTop() int { return 0 }

// NewState returns the new open state of a native popover toggle event.
func (Event) NewState() string { return "" }
