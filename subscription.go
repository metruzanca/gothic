package gothic

import "time"

// Sub describes a client event source declared by a model's Subscriptions
// method. Construct subs with Every, OnVisibility, OnOnline, or OnResize.
type Sub struct{}

// Every returns a subscription that delivers msg every d while it is active.
func Every(d time.Duration, msg Msg) Sub {
	return Sub{}
}

// OnVisibility returns a subscription that delivers VisibilityChanged when the
// document becomes visible or hidden.
func OnVisibility() Sub {
	return Sub{}
}

// OnOnline returns a subscription that delivers OnlineChanged when the browser
// goes online or offline.
func OnOnline() Sub {
	return Sub{}
}

// OnResize returns a subscription that delivers Resize with the current window
// size when it starts and whenever the window resizes.
func OnResize() Sub {
	return Sub{}
}

// Resize is delivered by OnResize with the current window dimensions.
type Resize struct {
	Width  int
	Height int
}

// VisibilityChanged is delivered by OnVisibility.
type VisibilityChanged struct {
	Visible bool
}

// OnlineChanged is delivered by OnOnline.
type OnlineChanged struct {
	Online bool
}
