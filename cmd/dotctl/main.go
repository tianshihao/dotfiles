package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/charmbracelet/x/term"
	"github.com/tianshihao/dotfiles/internal/config"
	"github.com/tianshihao/dotfiles/internal/syncer"
	"github.com/tianshihao/dotfiles/internal/tui"
)

const usage = `dotctl — review and deploy dotfiles

  dotctl                          Open the interactive terminal UI
  dotctl status                   Summarize apps on this machine
  dotctl plan APP [--json]        Preview without writing
  dotctl diff APP PATH            Show line changes, local to repository
  dotctl check APP                Check source files (headless for Neovim)
  dotctl resolve APP PATH --keep  Stage a local exception
  dotctl resolve APP PATH --repo  Stage the repository version
  dotctl apply APP                Review and confirm deployment
  dotctl verify APP               Verify managed files and app check
  dotctl capture APP PATH         Preview local -> repo; add --write ID to save
  dotctl rollback APP             Undo the latest batch, including decisions

Examples:
  dotctl plan nvim
  dotctl apply nvim --plan ID
  dotctl resolve nvim lazy-lock.json --keep

Use DOTCTL_CONFIG to select dotfiles.yaml, DOTCTL_HOME for private state.
Paths are relative to the app source. No command commits or pushes changes.`

func manifest() (string, error) {
	if p := os.Getenv("DOTCTL_CONFIG"); p != "" {
		return filepath.Abs(p)
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for dir := wd; ; dir = filepath.Dir(dir) {
		f := filepath.Join(dir, "dotfiles.yaml")
		if _, err := os.Stat(f); err == nil {
			return f, nil
		}
		if filepath.Dir(dir) == dir {
			break
		}
	}
	exe, err := os.Executable()
	if err == nil {
		for _, dir := range []string{filepath.Dir(exe), filepath.Dir(filepath.Dir(exe))} {
			name := filepath.Join(dir, "dotfiles.yaml")
			if _, err = os.Stat(name); err == nil {
				return name, nil
			}
		}
	}
	return "", errors.New("run in your dotfiles repository or set DOTCTL_CONFIG")
}
func confirm(prompt string) error {
	fmt.Print(prompt + " [y/N] ")
	input, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil || !strings.EqualFold(strings.TrimSpace(input), "y") {
		return errors.New("cancelled")
	}
	return nil
}
func show(p *syncer.Plan) {
	fmt.Printf("%s  %s\n  %s -> %s\n", p.App, p.ID, p.Source, p.Target)
	count := 0
	for _, c := range p.Changes {
		if c.Kind == "adopt" {
			count++
			continue
		}
		fmt.Printf("  %-10s %-32s %s\n", c.Kind, c.Path, c.Detail)
	}
	fmt.Printf("  %d unchanged, %d matching files to register\n", p.Unchanged, count)
	if p.Blocked {
		fmt.Println("  Blocked. Open dotctl or resolve each conflict.")
	}
}
func run(args []string) error {
	if len(args) == 1 && slices.Contains([]string{"--help", "-h", "help"}, args[0]) {
		fmt.Println(usage)
		return nil
	}
	file, err := manifest()
	if err != nil {
		return err
	}
	cfg, err := config.Load(file)
	if err != nil {
		return err
	}
	state := os.Getenv("DOTCTL_HOME")
	if state == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		state = filepath.Join(home, ".dotctl")
	}
	if !filepath.IsAbs(state) {
		return errors.New("DOTCTL_HOME must be absolute")
	}
	var apps []string
	for name := range cfg.Apps {
		apps = append(apps, name)
	}
	slices.Sort(apps)
	if i := slices.Index(apps, "nvim"); i > 0 {
		apps = append([]string{"nvim"}, slices.Delete(apps, i, i+1)...)
	}
	engine := func(name string) syncer.Engine {
		a := cfg.Apps[name]
		scope := fmt.Sprintf("%x", sha256.Sum256([]byte(a.Source+"\x00"+a.Target+"\x00"+a.Rename)))
		return syncer.Engine{Name: name, Rule: a, Dir: filepath.Join(state, "state", name, scope[:20]), Guard: func(target string) error {
			return cfg.ValidateTarget(name, target, filepath.Dir(file), state)
		}}
	}
	fresh := func(name string) error {
		current, err := config.Load(file)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(cfg.Apps[name], current.Apps[name]) {
			return errors.New("YAML changed; restart dotctl to review")
		}
		return nil
	}
	if len(args) == 0 {
		args = []string{"tui"}
		if !term.IsTerminal(os.Stdout.Fd()) || !term.IsTerminal(os.Stdin.Fd()) {
			args = []string{"status"}
		}
	}
	cmd := args[0]
	if cmd == "tui" && len(args) == 1 {
		return tui.Run(apps, func(name string) (tui.Plan, error) {
			p, err := engine(name).Plan()
			if err != nil {
				return tui.Plan{}, err
			}
			t := tui.Plan{ID: p.ID, Target: p.Target, Blocked: p.Blocked, Pending: p.Pending, Diff: p.Diff}
			for _, c := range p.Changes {
				t.Changes = append(t.Changes, tui.Change{Path: c.Path, Kind: c.Kind, Detail: c.Detail})
			}
			return t, nil
		}, func(name, id string) (string, error) {
			if err := fresh(name); err != nil {
				return "", err
			}
			batch, err := engine(name).Apply(id)
			return "Applied & verified · " + batch, err
		}, func(name, id, k, choice string) error { return engine(name).Resolve(id, k, choice) })
	}
	if cmd == "status" && len(args) == 1 {
		var errs []error
		for _, name := range apps {
			p, err := engine(name).Plan()
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", name, err))
				continue
			}
			status := "in sync"
			if p.Pending {
				status = "ready"
			}
			if p.Blocked {
				status = "blocked"
			}
			fmt.Printf("%-18s %-10s %s\n", name, status, p.Target)
		}
		return errors.Join(errs...)
	}
	if len(args) < 2 {
		return errors.New(usage)
	}
	name := args[1]
	if _, ok := cfg.Apps[name]; !ok {
		return fmt.Errorf("unknown or disabled app %q; available: %s", name, strings.Join(apps, ", "))
	}
	e := engine(name)
	flags := args[2:]
	if cmd == "rollback" && len(flags) == 0 {
		batch, err := e.RollbackWithReview(func(id string, paths []string) error {
			fmt.Println("Restore batch", id)
			for _, p := range paths {
				fmt.Println(" ", p)
			}
			return confirm("Undo this " + name + " batch?")
		})
		if err == nil {
			fmt.Println("Rolled back", batch)
		}
		return err
	}
	if (cmd == "check" || cmd == "verify") && len(flags) == 0 {
		if cmd == "check" {
			err = e.Check()
		} else {
			err = e.Verify()
		}
		if err == nil {
			fmt.Printf("%s %s OK\n", name, cmd)
		}
		return err
	}
	p, err := e.Plan()
	if err != nil {
		return err
	}
	switch cmd {
	case "plan":
		switch {
		case len(flags) == 0:
			show(p)
		case len(flags) == 1 && flags[0] == "--json":
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(p); err != nil {
				return err
			}
		default:
			return errors.New(usage)
		}
		if p.Blocked {
			return syncer.ErrBlocked
		}
		return nil
	case "apply":
		show(p)
		if p.Blocked {
			return syncer.ErrBlocked
		}
		if len(flags) == 2 && flags[0] == "--plan" {
			if flags[1] != p.ID {
				return syncer.ErrStale
			}
		} else if len(flags) != 0 {
			return errors.New(usage)
		} else if p.Pending {
			if err := confirm("Apply this plan?"); err != nil {
				return err
			}
		}
		if !p.Pending {
			return e.Verify()
		}
		if err := fresh(name); err != nil {
			return err
		}
		batch, err := e.Apply(p.ID)
		if err == nil {
			fmt.Println("Applied and verified batch", batch)
		}
		return err
	case "resolve":
		if len(flags) != 2 || (flags[1] != "--keep" && flags[1] != "--repo") {
			return errors.New(usage)
		}
		if err = e.Resolve(p.ID, filepath.ToSlash(flags[0]), flags[1][2:]); err != nil {
			return err
		}
		fmt.Println("Decision staged. Review with dotctl plan " + name)
		return nil
	case "diff":
		if len(flags) != 1 {
			return errors.New(usage)
		}
		diff, err := p.Diff(filepath.ToSlash(flags[0]))
		if err == nil {
			fmt.Println(diff)
		}
		return err
	case "capture":
		if len(flags) != 1 && (len(flags) != 3 || flags[1] != "--write") {
			return errors.New(usage)
		}
		if len(flags) == 3 && flags[2] != p.ID {
			return syncer.ErrStale
		}
		msg, err := e.Capture(p.ID, filepath.ToSlash(flags[0]), len(flags) == 3)
		if err == nil {
			fmt.Println(msg)
		}
		return err
	default:
		return errors.New(usage)
	}
}
func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "dotctl:", err)
		if errors.Is(err, syncer.ErrBlocked) {
			os.Exit(2)
		}
		if errors.Is(err, syncer.ErrStale) {
			os.Exit(3)
		}
		os.Exit(1)
	}
}
