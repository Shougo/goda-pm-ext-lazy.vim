package lazy

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Shougo/goda-pm.vim/pm"
)

// runVim runs Vim with the runtime of this repository and of goda-pm.vim
// (its helpers, from the module cache), and the script; the script writes
// the errors to $GODA_PM_TEST_RESULT. It skips the test without Vim.
func runVim(t *testing.T, script string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		// The vim of the runner is that of Git for Windows (MSYS2): it
		// takes C:\... for a relative path.
		t.Skip("no Vim for Windows")
	}
	vim, err := exec.LookPath("vim")
	if err != nil {
		t.Skip("no vim")
	}
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/Shougo/goda-pm.vim").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	pmDir := strings.TrimSpace(string(out))
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	result := filepath.Join(t.TempDir(), "result")
	cmd := exec.Command(vim, "-u", "NONE", "-i", "NONE", "-N", "-n", "-es",
		"--cmd", "set runtimepath^="+strings.ReplaceAll(root, ",", `\,`)+","+strings.ReplaceAll(pmDir, ",", `\,`),
		"-S", script)
	cmd.Env = append(environ(), "GODA_PM_TEST_RESULT="+result)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Logf("vim: %v %s", err, stderr.String())
	}
	b, err := os.ReadFile(result)
	if err != nil {
		t.Fatalf("no result: %v %s", err, stderr.String())
	}
	return strings.TrimSpace(string(b))
}

// vimLinesHost gives the lines of on_lua as Vim script makes them.
type vimLinesHost struct{ fakeHost }

func (h *vimLinesHost) Call(ctx context.Context, fn string, args ...any) (any, error) {
	if fn == "goda_pm#ext#lazy#_generate_on_lua" {
		var lines []any
		for _, m := range args[0].(pm.Plugin).Strings("on_lua") {
			lines = append(lines, "let g:goda_pm#ext#_on_lua_plugins['"+m+"'] = v:true")
		}
		return lines, nil
	}
	return h.fakeHost.Call(ctx, fn, args...)
}

// TestStateLinesInVim sources the lines MakeState gives in Vim: those of
// on_lua too (in Vim, where the Lua loader is not).
func TestStateLinesInVim(t *testing.T) {
	r, err := MakeState(context.Background(), &vimLinesHost{}, []pm.Plugin{
		{"name": "lua", "on_lua": "mod"},
		{"name": "cmd", "on_cmd": "Foo", "on_event": "MyEvent"},
	})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	state := filepath.Join(dir, "state.vim")
	if err := os.WriteFile(state, []byte(strings.Join(r.StateLines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "test.vim")
	if err := os.WriteFile(script, []byte(`try
  source `+state+`
  call assert_equal({'mod': v:true}, g:goda_pm#ext#_on_lua_plugins)
catch
  call add(v:errors, v:exception .. ' ' .. v:throwpoint)
endtry
call writefile(v:errors, $GODA_PM_TEST_RESULT)
qall!
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if s := runVim(t, script); s != "" {
		t.Errorf("errors:\n%s", s)
	}
}

// TestGenerate runs testdata/generate.vim in Vim, with the runtime of
// goda-pm.vim (its helpers) from the module cache: the dummy commands,
// mappings and on_lua lines the Vim script makes.
func TestGenerate(t *testing.T) {
	script, err := filepath.Abs(filepath.Join("testdata", "generate.vim"))
	if err != nil {
		t.Fatal(err)
	}
	if s := runVim(t, script); s != "" {
		t.Errorf("errors:\n%s", s)
	}
}

// TestSourceEvents runs testdata/source_events.vim in Vim: an event is
// fired again after its lazy plugins are sourced only when they add
// autocommands for it.
func TestSourceEvents(t *testing.T) {
	script, err := filepath.Abs(filepath.Join("testdata", "source_events.vim"))
	if err != nil {
		t.Fatal(err)
	}
	if s := runVim(t, script); s != "" {
		t.Errorf("errors:\n%s", s)
	}
}

// environ is that of the test without the variables of a Vim or a Neovim
// it may run in (a terminal of it, goda-term-ui-shell.vim): their runtime
// ($VIMRUNTIME of Neovim for Vim, say) would be that of the editor of the
// test, without its syntax and highlights.
func environ() []string {
	var env []string
	for _, e := range os.Environ() {
		name, _, _ := strings.Cut(e, "=")
		switch name {
		case "VIM", "VIMRUNTIME", "MYVIMRC", "VIMINIT", "NVIM", "NVIM_LISTEN_ADDRESS":
			continue
		}
		env = append(env, e)
	}
	return env
}
