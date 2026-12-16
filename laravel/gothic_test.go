package gothiclaravel

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	core "github.com/metruzanca/gothic"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type testModel struct{ Text string }

func (m testModel) Init() Cmd { return nil }

func (m testModel) Update(Msg) (Model, Cmd) { return m, nil }

func (m testModel) View() Component {
	return ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<div data-gothic-root="app">`+m.Text+`</div>`)
		return err
	})
}

func TestPageRendersMarkupInThePackageLayout(t *testing.T) {
	options := laravel.Options{
		Packages: []laravel.Package{New()},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/", func(r *web.Request) *web.Response {
				head.Merge(r.Context(), head.Head{Title: "Todo"})
				return Page(r, testModel{Text: "hello"})
			})
		}},
	}
	client := laraveltest.New(t, options)
	res := client.Get("/").AssertOK()
	for _, want := range []string{
		"hello",
		`data-gothic-root="app"`,
		"window.__gothic",
		`"csrfHeader":"X-CSRF-TOKEN"`,
		"<title>Todo",
	} {
		res.AssertSee(want)
	}
}

func TestPackageServesAssets(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{New()}})
	res := client.Get(FrameworkPrefix + "/runtime.js").AssertOK()
	if !strings.Contains(res.Body, "export") {
		t.Fatalf("runtime body does not look like a module:\n%s", res.Body)
	}
	client.Get(FrameworkPrefix + "/missing.js").AssertNotFound()
}

func TestFailWritesTheGothicEnvelope(t *testing.T) {
	res := Fail(&Error{
		Status:  http.StatusUnprocessableEntity,
		Code:    "invalid_argument",
		Message: "write something first",
		Fields:  map[string]string{"text": "required"},
	})
	if res.Status != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d", res.Status)
	}
	body := renderResponse(t, res)
	for _, want := range []string{
		`"code":"invalid_argument"`,
		`"message":"write something first"`,
		`"text":"required"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("envelope missing %q: %s", want, body)
		}
	}
}

func TestFailHidesPlainErrors(t *testing.T) {
	body := renderResponse(t, Fail(errors.New("database password is hunter2")))
	if strings.Contains(body, "hunter2") {
		t.Errorf("plain error leaked to the client: %s", body)
	}
	if !strings.Contains(body, `"message":"internal server error"`) {
		t.Errorf("missing internal message: %s", body)
	}
}

func renderResponse(t *testing.T, res *web.Response) string {
	t.Helper()
	return string(res.Body)
}

type validateArgs struct {
	Text string `json:"text"`
}

func (f *validateArgs) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Text, rule.Required))
}

func TestProcedureValidation(t *testing.T) {
	options := laravel.Options{
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			NewRegistrar(route).RegisterProcedure(core.Procedure{
				Name: "Add",
				Bind: func(body []byte) (any, error) {
					var args validateArgs
					if err := core.UnmarshalArg(body, &args); err != nil {
						return nil, err
					}
					return &args, nil
				},
				Run: func(ctx context.Context, args any) (any, error) {
					return "ok", nil
				},
			})
		}},
	}
	client := laraveltest.New(t, options)
	res := client.PostJSON("/_gothic/rpc/Add", map[string]any{
		"args": []any{map[string]any{"text": ""}},
	})
	if res.Status != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, body = %s", res.Status, res.Body)
	}
	for _, want := range []string{`"validation_failed"`, `"text"`, `"The text field is required."`} {
		if !strings.Contains(res.Body, want) {
			t.Errorf("body missing %q: %s", want, res.Body)
		}
	}
}

func TestRouteURL(t *testing.T) {
	options := laravel.Options{
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/posts/{post}", func(r *web.Request) *web.Response {
				return web.Text("post")
			}).Name("posts.show")
			route.Get("/link", func(r *web.Request) *web.Response {
				link, err := RouteURL(r.Context(), "posts.show", "post", "42")
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(link)
			})
		}},
	}
	client := laraveltest.New(t, options)
	client.Get("/link").AssertOK().AssertSee("/posts/42")
}

func TestPageWithProps(t *testing.T) {
	options := laravel.Options{
		Packages: []laravel.Package{New()},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/page", func(r *web.Request) *web.Response {
				return PageWithProps(r, core.PageProps{Name: "posts.show", Props: "hello"}, func(props core.PageProps) testModel {
					return testModel{Text: props.Name + ":" + props.Props.(string)}
				})
			})
		}},
	}
	client := laraveltest.New(t, options)
	client.Get("/page").AssertOK().AssertSee("posts.show:hello")
}

type formTextArgs struct {
	Text string `json:"text"`
}

func TestProcedureFormRedirect(t *testing.T) {
	options := laravel.Options{
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			NewRegistrar(route).RegisterProcedure(core.Procedure{
				Name: "FormEcho",
				Bind: func(body []byte) (any, error) {
					var args formTextArgs
					if err := core.UnmarshalArg(body, &args); err != nil {
						return nil, err
					}
					return &args, nil
				},
				Run: func(ctx context.Context, args any) (any, error) {
					return args.(*formTextArgs).Text, nil
				},
			})
		}},
	}
	client := laraveltest.New(t, options).WithoutRedirects()
	res := client.Post("/_gothic/rpc/FormEcho", url.Values{"text": {"hi"}, "_redirect": {"/done"}})
	if res.Status != http.StatusSeeOther {
		t.Fatalf("status = %d, body = %s", res.Status, res.Body)
	}
	if got := res.Header.Get("Location"); got != "/done" {
		t.Fatalf("location = %q, want /done", got)
	}
}
