package genddl

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	out := filepath.Join(t.TempDir(), "schema.sql")
	if err := Run("testdata/selfref/schema.go", []string{"-driver=pg", "-outpath=" + out}, "test"); err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), `CREATE TABLE "category"`) {
		t.Errorf("want the category table, got:\n%s", got)
	}
}

func TestRun__KeepsOutputOnError(t *testing.T) {
	out := filepath.Join(t.TempDir(), "schema.sql")
	const previous = "-- previous DDL\n"
	if err := os.WriteFile(out, []byte(previous), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Run("testdata/unsupportedtype/schema.go", []string{"-driver=pg", "-outpath=" + out}, "test")
	if err == nil || !strings.Contains(err.Error(), "unsupported type: chan int, column=events") {
		t.Fatalf("unexpected error: %v", err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != previous {
		t.Errorf("the output file was changed:\n%s", got)
	}
}

func TestRun__InvalidArguments(t *testing.T) {
	out := filepath.Join(t.TempDir(), "schema.sql")
	for want, args := range map[string][]string{
		"-outpath is required":           {"-driver=pg"},
		"undefined driver name: unknown": {"-driver=unknown", "-outpath=" + out},
	} {
		err := Run("testdata/selfref/schema.go", args, "test")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want error %q, got: %v", want, err)
		}
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("the output file must not be created: %v", err)
	}
}
