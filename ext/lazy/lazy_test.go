package lazy

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/Shougo/goda-pm.vim/pm"
	"github.com/Shougo/goda.vim/sdk"
)

// fakeHost is the editor of MakeState: the dummy mappings of on_map (a
// string, all in mode "n") and the dummy commands of on_cmd, the lines of
// on_lua, the events of exists; and the plugins it was asked the
// commands of (the lazy ones), and the errors printed.
type fakeHost struct {
	events map[string]bool
	asked  []string
	errors []string
}

func (h *fakeHost) Meta() sdk.Meta { return sdk.Meta{} }

func (h *fakeHost) Call(_ context.Context, fn string, args ...any) (any, error) {
	switch fn {
	case "goda_pm#ext#lazy#_generate_dummy_mappings":
		var ds, lines []any
		for _, m := range args[0].(pm.Plugin).Strings("on_map") {
			ds = append(ds, []any{"n", m})
			lines = append(lines, "nnoremap "+m)
		}
		return map[string]any{"dummys": ds, "stateLines": lines}, nil
	case "goda_pm#ext#lazy#_generate_dummy_commands":
		h.asked = append(h.asked, args[0].(pm.Plugin).Name())
		var ds, lines []any
		for _, c := range args[0].(pm.Plugin).Strings("on_cmd") {
			ds = append(ds, c)
			lines = append(lines, "command "+c)
		}
		return map[string]any{"dummys": ds, "stateLines": lines}, nil
	case "goda_pm#ext#lazy#_generate_on_lua":
		var lines []any
		for _, m := range args[0].(pm.Plugin).Strings("on_lua") {
			lines = append(lines, "lua "+m)
		}
		return lines, nil
	case "exists":
		if h.events[strings.TrimPrefix(args[0].(string), "##")] {
			return int64(1), nil
		}
		return int64(0), nil
	}
	return nil, nil
}

func (h *fakeHost) Notify(_ context.Context, fn string, args ...any) error {
	if fn == "goda_pm#util#_error" {
		h.errors = append(h.errors, args[0].(string))
	}
	return nil
}

func (h *fakeHost) Eval(context.Context, string) (any, error) { return nil, nil }
func (h *fakeHost) Cmd(context.Context, string) error         { return nil }

func TestMakeState(t *testing.T) {
	h := &fakeHost{events: map[string]bool{"InsertEnter": true}}
	plugins := []pm.Plugin{
		{"name": "eager"},
		{"name": "lazy", "lazy": true},
		{"name": "cmd", "on_cmd": []any{"Foo", "Bar"}},
		{"name": "map", "on_map": "<Plug>(map)", "on_event": []any{"InsertEnter", "MyEvent"}},
		{"name": "lua", "on_lua": "mod", "on_event": "InsertEnter"},
		// Duplicated: printed, and given all the same.
		{"name": "dup", "on_cmd": "Foo", "on_map": "<Plug>(map)"},
	}
	r, err := MakeState(context.Background(), h, plugins)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(r.Plugins); got != len(plugins) {
		t.Fatalf("%d plugins", got)
	}
	// The lazy ones: "lazy" or a key on_*.
	if want := []string{"lazy", "cmd", "map", "lua", "dup"}; !slices.Equal(h.asked, want) {
		t.Errorf("lazy %q, want %q", h.asked, want)
	}
	for _, p := range r.Plugins[:2] {
		if p.Has("dummy_commands") || p.Has("dummy_mappings") {
			t.Errorf("%s: %v", p.Name(), p)
		}
	}
	if got := r.Plugins[2]["dummy_commands"]; !slices.Equal(got.([]any), []any{"Foo", "Bar"}) {
		t.Errorf("dummy_commands %v", got)
	}
	if got := r.Plugins[3]["dummy_mappings"].([]any); len(got) != 1 || !slices.Equal(got[0].([]any), []any{"n", "<Plug>(map)"}) {
		t.Errorf("dummy_mappings %v", got)
	}
	wantErrors := []string{
		`Duplicated on_map is detected: "<Plug>(map)" for mode "n" in "dup"`,
		`Duplicated on_cmd is detected: "Foo" in "dup"`,
	}
	if !slices.Equal(h.errors, wantErrors) {
		t.Errorf("errors %q, want %q", h.errors, wantErrors)
	}

	// The lines after the fixed ones: the mappings in a function at
	// SafeState, the commands, on_lua, and an autocommand of each event
	// once (User for those the editor does not have).
	got := r.StateLines[len(stateLines):]
	want := []string{
		"function! s:define_on_map() abort",
		"nnoremap <Plug>(map)",
		"nnoremap <Plug>(map)",
		"endfunction",
		"autocmd goda_pm-ext-lazy SafeState * ++once call s:define_on_map()",
		"command Foo",
		"command Bar",
		"lua mod",
		"command Foo",
		"autocmd goda_pm-ext-lazy-on_event InsertEnter * call goda_pm#ext#lazy#_on_event('InsertEnter')",
		"autocmd goda_pm-ext-lazy-on_event User MyEvent call goda_pm#ext#lazy#_on_event('MyEvent')",
	}
	if !slices.Equal(got, want) {
		t.Errorf("lines:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !slices.Equal(r.StateLines[:len(stateLines)], stateLines) {
		t.Error("the fixed lines changed")
	}
}

func TestMakeStateNoLazy(t *testing.T) {
	r, err := MakeState(context.Background(), &fakeHost{}, []pm.Plugin{{"name": "eager"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := r.StateLines[len(stateLines):]; len(got) != 3 {
		t.Errorf("lines %q", got)
	}
}
