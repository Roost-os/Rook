package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunCheckValidAndInvalid(t *testing.T) {
	dir := t.TempDir()
	valid := filepath.Join(dir, "ok.rk")
	if err := os.WriteFile(valid, []byte("int a\nshow: a\n"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if err := runCheck([]string{valid}); err != nil {
		t.Fatalf("expected valid file to pass check, got: %v", err)
	}

	invalid := filepath.Join(dir, "bad.rk")
	if err := os.WriteFile(invalid, []byte("show: missing_var\n"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if err := runCheck([]string{invalid}); err == nil {
		t.Fatal("expected undeclared variable error, got nil")
	}
}

func TestRunExecute(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "hello.rk")
	if err := os.WriteFile(src, []byte("show: \"helloworld\"\n"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	code, err := runExecute([]string{src})
	if err != nil {
		t.Fatalf("runExecute error: %v", err)
	}
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
}
