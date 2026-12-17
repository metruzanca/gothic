// Package gothic provides the server and component runtime for gothic.
package gothic

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	pathpkg "path"
	"strings"
	"sync"
	"time"
)

// Component renders HTML into w.
type Component interface {
	Render(ctx context.Context, w io.Writer) error
}

type requestKey struct{}

// WithRequest returns a context that carries the current request. MountApp and
// WriteDocument do this so component Load functions can read the request.
func WithRequest(ctx context.Context, r *http.Request) context.Context {
	if r == nil {
		return ctx
	}
	return context.WithValue(ctx, requestKey{}, r)
}

// Request returns the request carried by ctx, or nil outside a request.
func Request(ctx context.Context) *http.Request {
	r, _ := ctx.Value(requestKey{}).(*http.Request)
	return r
}

// ComponentFunc adapts a function to Component.
type ComponentFunc func(ctx context.Context, w io.Writer) error

// Render implements Component.
func (f ComponentFunc) Render(ctx context.Context, w io.Writer) error {
	return f(ctx, w)
}

// RPCService is a marker interface. Embed it in an interface to declare the
// methods that gothic should expose as client-callable procedures.
type RPCService interface{}

// UnmarshalArgs decodes the JSON argument array sent by the client runtime.
func UnmarshalArgs(body []byte, dst ...any) error {
	var payload struct {
		Args []json.RawMessage `json:"args"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return BadRequest(fmt.Sprintf("gothic: decode arguments: %v", err))
	}
	if len(payload.Args) != len(dst) {
		return BadRequest(fmt.Sprintf("gothic: got %d arguments, want %d", len(payload.Args), len(dst)))
	}
	for i := range dst {
		if err := json.Unmarshal(payload.Args[i], dst[i]); err != nil {
			return BadRequest(fmt.Sprintf("gothic: argument %d: %v", i, err))
		}
	}
	return nil
}

// Msg is an application message. Following Bubble Tea, it is any value and is
// usually inspected with a type switch.
type Msg = any

// Cmd is a command that performs work and returns a message.
type Cmd func() Msg

const commandOnly = "gothic: Batch and Sequence run in the browser"

// Batch runs commands concurrently in the browser.
//
// The Go stub exists so Init and Update compile. The generated client code
// recognizes the call and dispatches every non-nil result.
func Batch(cmds ...Cmd) Cmd {
	return func() Msg { panic(commandOnly) }
}

// Sequence runs commands in order in the browser.
//
// The Go stub exists so Init and Update compile. The generated client code
// recognizes the call and dispatches every non-nil result in order.
func Sequence(cmds ...Cmd) Cmd {
	return func() Msg { panic(commandOnly) }
}

// Tick returns a command that waits for d and then delivers msg.
//
// The timer is cancelled when the app or component that started it is
// disposed. time.Duration values are passed in milliseconds to the browser
// runtime and use Go duration constants such as time.Second.
func Tick(d time.Duration, msg Msg) Cmd {
	return func() Msg { panic("gothic: Tick runs in the browser") }
}

// Latest wraps cmd so that starting another Latest command at the same call
// site cancels the previous one. Use it for search and filter requests where a
// stale response must not overwrite a newer one.
func Latest(cmd Cmd) Cmd {
	return func() Msg { panic("gothic: Latest runs in the browser") }
}

// Emit sends msg to the App from a stateful component. It is only valid in a
// component's Init, Update, or commands.
func Emit(msg Msg) Cmd {
	return func() Msg { panic("gothic: Emit runs in the browser") }
}

// CommandFailed is delivered to a model when a command throws or rejects in
// the browser. Intentional cancellation does not produce it.
type CommandFailed struct {
	// Procedure is the RPC name that failed, when known.
	Procedure string
	// Message is the error message.
	Message string
	// Code is the machine-readable error code, when known.
	Code string
}

// RuntimeError is delivered to a model when Update throws in the browser. If
// handling RuntimeError also throws, the loop reports the error and keeps
// running instead of redispatching.
type RuntimeError struct {
	// Phase is the failing loop phase, currently "update".
	Phase string
	// Message is the error message.
	Message string
}

// StreamFailed is delivered when a streaming procedure subscription fails
// before or while reading events. Cancellation does not produce it.
type StreamFailed struct {
	// Procedure is the streaming RPC name.
	Procedure string
	// Message is the error message.
	Message string
	// Code is the machine-readable error code, when known.
	Code string
}

// LoadFailed is delivered to a stateful component when its Load RPC fails.
type LoadFailed struct {
	// Message is the error message.
	Message string
}

// Children marks a pure component props field that receives child content.
//
// Embed it in a pure component props struct to let the component accept
// children, then render them with { props.Children } in the view.
type Children struct{}

// PropsChanged is dispatched to a stateful component when its props change.
// Initial is true on mount, so Update can seed local state from props once.
type PropsChanged struct {
	Initial bool
}

// Model is a Bubble Tea-style application model. Init is optional: when a
// model defines func (m Model) Init() Cmd, the generated client runs its
// command after the first render.
type Model interface {
	Update(Msg) (Model, Cmd)
	View() Component
}

// App is a gothic application built from a Model.
type App struct {
	initial Model
	model   func(*http.Request) Model
}

// NewApp creates an application from its initial model.
func NewApp(initial Model) *App {
	return &App{initial: initial}
}

// NewAppFunc creates an application whose initial model depends on the
// request. Use it with MountApp to render deep links from the URL.
func NewAppFunc[M Model](model func(*http.Request) M) *App {
	return &App{model: func(r *http.Request) Model { return model(r) }}
}

func (a *App) view(r *http.Request) (Model, Component, error) {
	model := a.initial
	if a.model != nil {
		model = a.model(r)
	}
	if model == nil {
		return nil, nil, fmt.Errorf("gothic: app model is nil")
	}
	return model, model.View(), nil
}

type registeredAsset struct {
	data        []byte
	contentType string
}

var (
	moduleMu   sync.RWMutex
	assets     = map[string]registeredAsset{}
	assetURLs  = map[string]string{}
	moduleURLs = map[string]string{}
)

// RegisterModule registers a generated JavaScript module. The module is served
// at a content-hashed URL, so a change to its bytes always changes the URL.
// Generated code calls this from init.
func RegisterModule(path string, data []byte) {
	hashed := modulePath(path, data)
	moduleMu.Lock()
	defer moduleMu.Unlock()
	assets[hashed] = registeredAsset{data: data, contentType: "text/javascript; charset=utf-8"}
	assetURLs[path] = hashed
	moduleURLs[path] = hashed
}

// RegisterAsset registers a static asset served by Assets at a content-hashed
// URL. contentType is the response Content-Type. The asset is addressed with
// AssetURL.
func RegisterAsset(path, contentType string, data []byte) {
	hashed := modulePath(path, data)
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	moduleMu.Lock()
	defer moduleMu.Unlock()
	assets[hashed] = registeredAsset{data: data, contentType: contentType}
	assetURLs[path] = hashed
}

// AssetURL returns the content-hashed URL of a registered asset, or the
// logical path when the asset is not registered.
func AssetURL(path string) string {
	moduleMu.RLock()
	defer moduleMu.RUnlock()
	if hashed, ok := assetURLs[path]; ok {
		return hashed
	}
	return path
}

// ModuleURL returns the content-hashed URL of a registered module, or the
// logical path when the module is not registered. Generated views use it for
// the module script tag, and the import map uses it for component imports.
func ModuleURL(path string) string {
	moduleMu.RLock()
	defer moduleMu.RUnlock()
	if hashed, ok := moduleURLs[path]; ok {
		return hashed
	}
	return path
}

// ImportMap returns an import map for the registered modules, or an empty
// string when every module is already referenced by its hashed URL.
func ImportMap() string {
	moduleMu.RLock()
	defer moduleMu.RUnlock()
	imports := map[string]string{}
	for logical, hashed := range moduleURLs {
		if logical != hashed {
			imports[logical] = hashed
		}
	}
	if len(imports) == 0 {
		return ""
	}
	data, err := json.Marshal(map[string]any{"imports": imports})
	if err != nil {
		return ""
	}
	return "<script type=\"importmap\">" + string(data) + "</script>\n"
}

func modulePath(logical string, data []byte) string {
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:8])
	ext := pathpkg.Ext(logical)
	base := strings.TrimSuffix(logical, ext)
	return base + "." + hash + ext
}

func lookupAsset(path string) (registeredAsset, bool) {
	moduleMu.RLock()
	defer moduleMu.RUnlock()
	asset, ok := assets[path]
	return asset, ok
}
