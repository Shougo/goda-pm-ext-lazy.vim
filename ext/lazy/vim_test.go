package lazy

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestGenerate runs testdata/generate.vim in Vim, with the runtime of
// goda-pm.vim (its helpers) from the module cache: the dummy commands,
// mappings and on_lua lines the Vim script makes.
func TestGenerate(t *testing.T) {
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
	script, err := filepath.Abs(filepath.Join("testdata", "generate.vim"))
	if err != nil {
		t.Fatal(err)
	}
	result := filepath.Join(t.TempDir(), "result")
	cmd := exec.Command(vim, "-u", "NONE", "-i", "NONE", "-N", "-n", "-es",
		"--cmd", "set runtimepath^="+strings.ReplaceAll(root, ",", `\,`)+","+strings.ReplaceAll(pmDir, ",", `\,`),
		"-S", script)
	cmd.Env = append(os.Environ(), "GODA_PM_TEST_RESULT="+result)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Logf("vim: %v %s", err, stderr.String())
	}
	b, err := os.ReadFile(result)
	if err != nil {
		t.Fatalf("no result: %v %s", err, stderr.String())
	}
	if s := strings.TrimSpace(string(b)); s != "" {
		t.Errorf("errors:\n%s", s)
	}
}
