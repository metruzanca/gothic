// Package gothic integrates a gothic app with a Laravel Go application.
//
// Install the package in bootstrap/app.go:
//
//	Packages: []laravel.Package{gothic.New()},
//
// Render a page from a route in the web group:
//
//	route.Get("/{path...}", func(r *web.Request) *web.Response {
//		return gothic.Page(r, func(r *web.Request) core.Model {
//			return Model{Items: todos.List(r.Session().ID())}
//		})
//	})
//
// Register the generated procedures on the same router:
//
//	gothic.RegisterProcedures(gothic.NewRegistrar(route), procedures{store})
package gothiclaravel

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"io/fs"
	"net/http"
	"strings"

	core "github.com/metruzanca/gothic"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/session"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// FrameworkPrefix is where the client runtime, generated modules, and
// procedure calls are served. The generated client resolves them here.
const FrameworkPrefix = core.FrameworkPrefix

// CSRFHeader is the header the client runtime sends Laravel's session token
// in. Laravel's ValidateCSRFToken accepts it.
const CSRFHeader = "X-CSRF-TOKEN"

//go:embed views
var views embed.FS

// Config holds the package settings.
type Config struct {
	// MaxBodyBytes limits procedure request bodies. It defaults to
	// core.DefaultMaxBodyBytes.
	MaxBodyBytes int64
}

// Package installs gothic in a Laravel application.
type Package struct {
	cfg Config
}

// New returns the package. Configure functions change the settings after the
// defaults are applied.
func New(configure ...func(*Config)) *Package {
	cfg := Config{MaxBodyBytes: core.DefaultMaxBodyBytes}
	for _, change := range configure {
		change(&cfg)
	}
	return &Package{cfg: cfg}
}

// Register installs the gothic view namespace and the asset routes. Laravel
// calls it while the application starts.
func (p *Package) Register(app *laravel.Registrar) error {
	files, err := fs.Sub(views, "views")
	if err != nil {
		return err
	}
	app.Views("gothic", files)
	app.Bare(func(route *routing.Router, _ *config.Config) {
		route.Handle("GET "+FrameworkPrefix+"/{path...}", core.Assets())
	})
	return nil
}

// PageData is the data the gothic package view receives.
type PageData struct {
	// Markup is the rendered app, including its state and module script.
	Markup template.HTML
}

// Page renders model into the gothic layout and returns it as a Laravel
// response. It must run on a route in the web group so the session and CSRF
// token are available. Set page metadata with head.Merge or the route's
// WithHead.
func Page(r *web.Request, model core.Model) *web.Response {
	markup, err := Markup(r, model)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("gothic::app", PageData{Markup: markup})
}

// PageWithProps renders a page built from props. The builder turns the page
// props into the app model, so the page name and its data are explicit.
func PageWithProps[M core.Model](r *web.Request, props core.PageProps, build func(core.PageProps) M) *web.Response {
	return Page(r, build(props))
}

// Markup renders the app for a host that owns the HTML shell. The returned
// markup carries the state script, the client config, and the module script.
func Markup(r *web.Request, model core.Model) (template.HTML, error) {
	ctx := core.WithClientConfig(r.Context(), core.ClientConfig{
		CSRFToken:  r.Session().Token(),
		CSRFHeader: CSRFHeader,
	})
	var b strings.Builder
	req := r.Request.WithContext(ctx)
	if err := core.NewApp(model).Render(&b, req); err != nil {
		return "", err
	}
	return template.HTML(b.String()), nil
}

// Registrar registers generated procedures as Laravel routes, one route per
// procedure, in the web group.
type Registrar struct {
	route        *routing.Router
	maxBodyBytes int64
}

// NewRegistrar returns a registrar that mounts procedures on route.
//
//	gothic.RegisterProcedures(gothic.NewRegistrar(route), procedures{store})
func NewRegistrar(route *routing.Router) Registrar {
	return Registrar{route: route, maxBodyBytes: core.DefaultMaxBodyBytes}
}

// WithMaxBodyBytes limits the body size of the procedures this registrar
// mounts.
func (r Registrar) WithMaxBodyBytes(n int64) Registrar {
	r.maxBodyBytes = n
	return r
}

// RegisterProcedure mounts one procedure at /_gothic/rpc/<name>, the path the
// generated client calls. When the bound arguments define a Rules method,
// Laravel validates them before the procedure runs.
func (r Registrar) RegisterProcedure(p core.Procedure) {
	if p.Stream {
		r.route.Post(FrameworkPrefix+"/rpc/"+p.Name, func(req *web.Request) *web.Response {
			return Fail(core.Errorf(http.StatusNotImplemented, "streaming_not_supported", "streaming procedures are not supported by the Laravel adapter"))
		})
		return
	}
	limit := r.maxBodyBytes
	if limit <= 0 {
		limit = core.DefaultMaxBodyBytes
	}
	r.route.Post(FrameworkPrefix+"/rpc/"+p.Name, func(req *web.Request) *web.Response {
		isForm := core.IsFormContentType(req.Header.Get("Content-Type"))
		if !core.IsJSONContentType(req.Header.Get("Content-Type")) && !isForm {
			return Fail(core.Errorf(http.StatusUnsupportedMediaType, "unsupported_media_type", "expected application/json or a form"))
		}
		body, err := io.ReadAll(io.LimitReader(req.Body, limit+1))
		if err != nil {
			return Fail(core.BadRequest(err.Error()))
		}
		if int64(len(body)) > limit {
			return Fail(core.Errorf(http.StatusRequestEntityTooLarge, "body_too_large", "request body exceeds %d bytes", limit))
		}
		argBody := body
		if isForm {
			argBody, err = core.FormArgs(body)
			if err != nil {
				return failFor(isForm, err)
			}
		}
		var args any
		if p.Bind != nil {
			args, err = p.Bind(argBody)
			if err != nil {
				return failFor(isForm, err)
			}
			if _, ok := args.(interface{ Rules() validation.Rules }); ok {
				errs, err := (validation.Validator{}).Validate(req.Context(), validation.Input{Target: args})
				if err != nil {
					return failFor(isForm, err)
				}
				if len(errs) > 0 {
					if isForm {
						return web.Fail(&web.InputError{Fields: errs})
					}
					return Fail(invalidFields(errs))
				}
			}
		}
		ctx := WithRequest(req.Context(), req)
		result, err := p.Run(ctx, args)
		if err != nil {
			return failFor(isForm, err)
		}
		if isForm {
			return web.Redirect(core.FormRedirect(req.Request, body)).WithStatus(http.StatusSeeOther)
		}
		return web.JSON(map[string]any{"result": result})
	})
}

// failFor renders an error as a form response or the gothic JSON envelope.
func failFor(form bool, err error) *web.Response {
	if !form {
		return Fail(err)
	}
	status := http.StatusInternalServerError
	message := "internal server error"
	var ge *core.Error
	if errors.As(err, &ge) {
		if ge.Status != 0 {
			status = ge.Status
		}
		if ge.Message != "" {
			message = ge.Message
		}
	}
	return web.Text(message).WithStatus(status)
}

// invalidFields renders Laravel validation errors in the gothic envelope.
func invalidFields(errs validation.Errors) error {
	fields := map[string]string{}
	for _, field := range errs {
		if len(field.Messages) > 0 {
			fields[field.Field] = field.Messages[0]
		}
	}
	return &core.Error{
		Status:  http.StatusUnprocessableEntity,
		Code:    "validation_failed",
		Message: "The given data was invalid.",
		Fields:  fields,
	}
}

// Fail renders err in the envelope the gothic runtime parses. A plain error
// becomes an internal error with a generic message.
func Fail(err error) *web.Response {
	status := http.StatusInternalServerError
	code := "internal"
	message := "internal server error"
	var fields map[string]string
	var ge *core.Error
	if errors.As(err, &ge) {
		if ge.Status != 0 {
			status = ge.Status
		}
		if ge.Code != "" {
			code = ge.Code
		}
		if ge.Message != "" {
			message = ge.Message
		}
		fields = ge.Fields
	}
	body := wireError{Code: code, Message: message, Fields: fields}
	return web.JSON(map[string]any{"error": body}).WithStatus(status)
}

type wireError struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

// Request returns the Laravel request a procedure runs for, or nil outside a
// procedure.
func Request(ctx context.Context) *web.Request {
	r, _ := ctx.Value(laravelRequestKey{}).(*web.Request)
	return r
}

// RouteURL builds a URL from a named Laravel route. Use it in a handler or a
// procedure to link to a route without repeating its path.
func RouteURL(ctx context.Context, name string, params ...any) (string, error) {
	return urls.Route(ctx, name, params...)
}

// Session returns the Laravel session a procedure runs for.
func Session(ctx context.Context) *session.Session {
	r := Request(ctx)
	if r == nil {
		return nil
	}
	return r.Session()
}

// User returns the authenticated user for a procedure, or nil for a guest.
func User[U any](ctx context.Context) *U {
	r := Request(ctx)
	if r == nil {
		return nil
	}
	return r.User[U]()
}

type laravelRequestKey struct{}

// WithRequest returns a context that carries the Laravel request.
func WithRequest(ctx context.Context, r *web.Request) context.Context {
	if r == nil {
		return ctx
	}
	return context.WithValue(ctx, laravelRequestKey{}, r)
}

// MarshalArgs encodes procedure arguments the way the client runtime does.
// It is a convenience for tests.
func MarshalArgs(args ...any) ([]byte, error) {
	return json.Marshal(map[string]any{"args": args})
}
