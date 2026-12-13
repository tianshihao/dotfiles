package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/tianshihao/dotfiles/internal/syncer"
)

type appStatus struct {
	Name   string `json:"app"`
	Status string `json:"status"`
	Target string `json:"target,omitempty"`
	Error  string `json:"error,omitempty"`
}

// Embed the original plan fields at the top level for existing CLI clients.
type result struct {
	*syncer.Plan
	Command string      `json:"command"`
	App     string      `json:"app,omitempty"`
	ID      string      `json:"id,omitempty"`
	OK      bool        `json:"ok"`
	Code    int         `json:"exitCode"`
	Error   string      `json:"error,omitempty"`
	Apps    []appStatus `json:"apps,omitempty"`
	Diff    string      `json:"diff,omitempty"`
	Path    string      `json:"path,omitempty"`
	Choice  string      `json:"choice,omitempty"`
	Batch   string      `json:"batch,omitempty"`
	Paths   []string    `json:"paths,omitempty"`
	Token   string      `json:"token,omitempty"`
	Preview bool        `json:"preview,omitempty"`
	Message string      `json:"message,omitempty"`
	machine bool
	text    io.Writer
}

func exitCode(err error) int {
	switch {
	case err == nil:
		return 0
	case errors.Is(err, syncer.ErrBlocked):
		return 2
	case errors.Is(err, syncer.ErrStale):
		return 3
	default:
		return 1
	}
}

func run(args []string) error { return execute(args, os.Stdout) }

func execute(args []string, out io.Writer) error {
	r := result{machine: slices.Contains(args, "--json"), text: out}
	if !r.machine {
		return r.dispatch(args)
	}
	r.text = io.Discard
	args = slices.DeleteFunc(slices.Clone(args), func(s string) bool { return s == "--json" })
	if len(args) == 0 {
		args = []string{"status"}
	}
	r.Command = args[0]
	if len(args) > 1 {
		r.App = args[1]
	}
	err := r.dispatch(args)
	r.Code, r.OK = exitCode(err), err == nil
	if err != nil {
		r.Error = err.Error()
	}
	if emitErr := json.NewEncoder(out).Encode(&r); emitErr != nil {
		return emitErr
	}
	return err
}

func (r *result) rollback(e syncer.Engine, flags []string) error {
	if len(flags) != 0 && (len(flags) != 2 || flags[0] != "--token") {
		return errors.New("usage: rollback APP [--token TOKEN]")
	}
	preview := errors.New("preview only")
	_, err := e.RollbackWithReview(func(id string, paths []string) error {
		r.Batch, r.Paths = id, paths
		data, err := json.Marshal([]any{e.Dir, e.Rule, id, paths})
		if err != nil {
			return err
		}
		token := fmt.Sprintf("%x", sha256.Sum256(data))[:24]
		if len(flags) == 2 {
			if flags[1] != token {
				return syncer.ErrStale
			}
			return nil
		}
		if r.machine {
			r.Preview, r.Token = true, token
			return preview
		}
		fmt.Fprintln(r.text, "Restore batch", id)
		for _, p := range paths {
			fmt.Fprintln(r.text, " ", p)
		}
		return confirm("Undo this " + e.Name + " batch?")
	})
	if errors.Is(err, preview) {
		return nil
	}
	if err == nil {
		fmt.Fprintln(r.text, "Rolled back", r.Batch)
	}
	return err
}
