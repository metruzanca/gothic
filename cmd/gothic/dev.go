package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/metruzanca/gothic/internal/compile"
)

type devConfig struct {
	root     string
	run      string
	debounce time.Duration
	poll     time.Duration
	watch    []string
	noMinify bool
}

type fileStamp struct {
	mod  int64
	size int64
}

type devStatus struct {
	Build string   `json:"build"`
	Error string   `json:"error,omitempty"`
	At    string   `json:"at,omitempty"`
	Files []string `json:"files,omitempty"`
}

type devChild struct {
	cmd      *exec.Cmd
	exited   chan struct{}
	err      error
	stopping bool
	build    string
}

type dev struct {
	cfg        devConfig
	root       string
	stateDir   string
	binPath    string
	statusPath string
	readyPath  string

	mu      sync.Mutex
	child   *devChild
	buildID string

	needGenerate bool
}

func runDev(parent context.Context, args []string) error {
	cfg := devConfig{debounce: 150 * time.Millisecond, poll: 250 * time.Millisecond}
	fs := flag.NewFlagSet("dev", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.StringVar(&cfg.root, "root", ".", "application directory")
	fs.StringVar(&cfg.run, "run", ".", "package to build and run, relative to the root")
	fs.DurationVar(&cfg.debounce, "debounce", cfg.debounce, "quiet time before rebuilding")
	fs.DurationVar(&cfg.poll, "poll", cfg.poll, "file polling interval")
	var watch string
	fs.StringVar(&watch, "watch", "", "extra directories to watch, comma separated")
	fs.BoolVar(&cfg.noMinify, "no-minify", false, "write readable JavaScript without minification")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() > 1 {
		return fmt.Errorf("usage: gothic dev [--no-minify] [path]")
	}
	root := cfg.root
	if fs.NArg() == 1 {
		root = fs.Arg(0)
	}
	if watch != "" {
		for _, dir := range strings.Split(watch, ",") {
			if dir = strings.TrimSpace(dir); dir != "" {
				cfg.watch = append(cfg.watch, dir)
			}
		}
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	cfg.root = abs

	ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	defer stop()

	d := &dev{
		cfg:        cfg,
		root:       abs,
		stateDir:   filepath.Join(abs, ".gothic"),
		binPath:    filepath.Join(abs, ".gothic", "app"),
		statusPath: filepath.Join(abs, ".gothic", "dev-status.json"),
		readyPath:  filepath.Join(abs, ".gothic", "dev-ready.json"),
	}
	if err := os.MkdirAll(d.stateDir, 0o755); err != nil {
		return err
	}
	return d.run(ctx)
}

func (d *dev) run(ctx context.Context) error {
	log.Printf("gothic dev: watching %s", d.root)
	if err := d.rebuild(ctx, true); err != nil {
		// Keep watching so a broken first build can be fixed in the editor.
		log.Printf("gothic dev: %v", err)
	}

	seen, err := d.scan()
	if err != nil {
		return err
	}
	pending := false
	var lastChange time.Time
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			d.stopChild()
			return nil
		case <-ticker.C:
			current, err := d.scan()
			if err != nil {
				log.Printf("gothic dev: scan: %v", err)
				continue
			}
			changed := diffSnapshots(seen, current)
			if len(changed) > 0 {
				d.noteChanges(changed)
				seen = current
				pending = true
				lastChange = time.Now()
			}
			if !pending || time.Since(lastChange) < d.cfg.debounce {
				continue
			}
			pending = false
			if err := d.rebuild(ctx, false); err != nil {
				log.Printf("gothic dev: %v", err)
			}
			after, err := d.scan()
			if err != nil {
				continue
			}
			if changed := diffSnapshots(seen, after); len(changed) > 0 {
				d.noteChanges(changed)
				seen = after
				pending = true
				lastChange = time.Now()
			}
		}
	}
}

func (d *dev) noteChanges(paths []string) {
	for _, path := range paths {
		if strings.HasSuffix(path, ".go") || filepath.Base(path) == "gothic.json" {
			d.needGenerate = true
			return
		}
	}
}

func (d *dev) rebuild(ctx context.Context, initial bool) error {
	if d.needGenerate || initial {
		var out bytes.Buffer
		if err := compile.Generate(d.root, &out, compile.Options{NoMinify: d.cfg.noMinify}); err != nil {
			d.writeStatus(devStatus{Build: d.currentBuild(), Error: err.Error(), At: time.Now().UTC().Format(time.RFC3339)})
			return fmt.Errorf("generate: %w", err)
		}
		d.needGenerate = false
		if strings.Contains(out.String(), "wrote") {
			log.Printf("gothic dev: %s", strings.TrimSpace(out.String()))
		}
	}

	log.Printf("gothic dev: building %s", d.cfg.run)
	cmd := exec.CommandContext(ctx, "go", "build", "-o", d.binPath, d.cfg.run)
	cmd.Dir = d.root
	var buildOut bytes.Buffer
	cmd.Stdout = &buildOut
	cmd.Stderr = &buildOut
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(buildOut.String())
		if msg == "" {
			msg = err.Error()
		}
		d.writeStatus(devStatus{Build: d.currentBuild(), Error: msg, At: time.Now().UTC().Format(time.RFC3339)})
		return fmt.Errorf("build: %w", err)
	}

	build := newBuildID()
	if err := d.startChild(ctx, build); err != nil {
		d.writeStatus(devStatus{Build: d.currentBuild(), Error: err.Error(), At: time.Now().UTC().Format(time.RFC3339)})
		return err
	}
	d.mu.Lock()
	d.buildID = build
	d.mu.Unlock()
	d.writeStatus(devStatus{Build: build, At: time.Now().UTC().Format(time.RFC3339)})
	return nil
}

func (d *dev) currentBuild() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.buildID
}

func (d *dev) startChild(ctx context.Context, build string) error {
	d.stopChild()
	_ = os.Remove(d.readyPath)

	cmd := exec.Command(d.binPath)
	cmd.Dir = d.root
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(),
		"GOTHIC_DEV=1",
		"GOTHIC_DEV_BUILD="+build,
		"GOTHIC_DEV_STATUS="+d.statusPath,
		"GOTHIC_DEV_READY_FILE="+d.readyPath,
	)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start app: %w", err)
	}
	child := &devChild{cmd: cmd, exited: make(chan struct{}), build: build}
	go func() {
		child.err = cmd.Wait()
		close(child.exited)
	}()
	d.mu.Lock()
	d.child = child
	d.mu.Unlock()

	deadline := time.NewTimer(10 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(25 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			d.stopChild()
			return ctx.Err()
		case <-child.exited:
			d.mu.Lock()
			if d.child == child {
				d.child = nil
			}
			d.mu.Unlock()
			if child.err != nil {
				return fmt.Errorf("app exited before it was ready: %w", child.err)
			}
			return errors.New("app exited before it was ready")
		case <-deadline.C:
			log.Printf("gothic dev: app did not report readiness, continuing")
			d.monitor(child)
			return nil
		case <-tick.C:
			if data, err := os.ReadFile(d.readyPath); err == nil {
				var ready struct {
					Addr string `json:"addr"`
				}
				_ = json.Unmarshal(data, &ready)
				if ready.Addr != "" {
					log.Printf("gothic dev: ready at http://%s", displayAddr(ready.Addr))
				} else {
					log.Printf("gothic dev: ready")
				}
				d.monitor(child)
				return nil
			}
		}
	}
}

func (d *dev) monitor(child *devChild) {
	go func() {
		<-child.exited
		d.mu.Lock()
		current := d.child == child
		stopping := child.stopping
		if current {
			d.child = nil
		}
		d.mu.Unlock()
		if !current || stopping {
			return
		}
		msg := "app exited"
		if child.err != nil {
			msg += ": " + child.err.Error()
		}
		d.writeStatus(devStatus{Build: child.build, Error: msg, At: time.Now().UTC().Format(time.RFC3339)})
		log.Printf("gothic dev: %s", msg)
	}()
}

func (d *dev) stopChild() {
	d.mu.Lock()
	child := d.child
	d.child = nil
	if child != nil {
		child.stopping = true
	}
	d.mu.Unlock()
	if child == nil {
		return
	}
	if child.cmd.Process != nil {
		_ = child.cmd.Process.Signal(syscall.SIGTERM)
	}
	select {
	case <-child.exited:
	case <-time.After(2 * time.Second):
		if child.cmd.Process != nil {
			_ = child.cmd.Process.Kill()
		}
		<-child.exited
	}
}

func (d *dev) writeStatus(status devStatus) {
	data, err := json.Marshal(status)
	if err != nil {
		return
	}
	tmp := d.statusPath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, d.statusPath)
}

func (d *dev) scan() (map[string]fileStamp, error) {
	roots := append([]string{d.root}, d.cfg.watch...)
	out := map[string]fileStamp{}
	for _, root := range roots {
		abs, err := filepath.Abs(root)
		if err != nil {
			return nil, err
		}
		err = filepath.WalkDir(abs, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if entry.IsDir() {
				if skipDir(entry.Name()) {
					return filepath.SkipDir
				}
				return nil
			}
			if skipFile(entry.Name()) {
				return nil
			}
			info, err := entry.Info()
			if err != nil {
				return nil
			}
			out[path] = fileStamp{mod: info.ModTime().UnixNano(), size: info.Size()}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func diffSnapshots(before, after map[string]fileStamp) []string {
	var changed []string
	for path, stamp := range after {
		if before[path] != stamp {
			changed = append(changed, path)
		}
	}
	for path := range before {
		if _, ok := after[path]; !ok {
			changed = append(changed, path)
		}
	}
	return changed
}

func skipDir(name string) bool {
	switch name {
	case ".git", ".gothic", "node_modules", "vendor":
		return true
	}
	return false
}

func skipFile(name string) bool {
	if strings.HasSuffix(name, "_gothic.go") || strings.HasSuffix(name, "_gothic.js") {
		return true
	}
	if strings.HasSuffix(name, "_test.go") {
		return true
	}
	switch {
	case strings.HasSuffix(name, ".db"),
		strings.Contains(name, ".db-"),
		strings.HasSuffix(name, ".sqlite"),
		strings.Contains(name, ".sqlite-"),
		strings.HasSuffix(name, ".log"),
		strings.HasSuffix(name, ".tmp"):
		return true
	}
	return false
}

func newBuildID() string {
	return fmt.Sprintf("%s-%d", time.Now().UTC().Format("20060102150405.000000"), os.Getpid())
}

func displayAddr(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	return net.JoinHostPort(host, port)
}
