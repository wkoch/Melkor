package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestNixSeedAndRetry(t *testing.T) {
	const item = "0123456789abcdfghijklmnpqrsvwxyz-nix-test"
	const runtime = "/nix/store/" + item
	base := t.TempDir()
	seed := filepath.Join(base, "seed")
	seedBin := filepath.Join(seed, "store", item, "bin")
	if err := os.MkdirAll(seedBin, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(path, content string, mode os.FileMode) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(seed, "runtime-path"), runtime+"\n", 0o644)
	manifest := filepath.Join(seed, "store-paths")
	write(manifest, runtime+"\n", 0o644)
	write(filepath.Join(seed, "registration"), "registro\n", 0o644)
	persist := filepath.Join(base, "persist")
	target := filepath.Join(base, "nix")
	marker := filepath.Join(target, "registrado")
	write(filepath.Join(seedBin, "nix-store"), "#!/bin/sh\ncase $1 in\n"+
		"--check-validity) test -f '"+marker+"' ;;\n"+
		"--load-db) grep -qx registro && echo ok > '"+marker+"' ;;\n"+
		"*) exit 1 ;;\nesac\n", 0o755)
	refused := errors.New("mount recusado")
	mount := func(from, to, kind string, flags uintptr, data string) error {
		if from != filepath.Join(persist, "nix") || to != target || flags != syscall.MS_BIND {
			t.Fatalf("montagem: %q %q %d", from, to, flags)
		}
		return nil
	}
	called := errors.New("exec")
	replace := func(program string, args, env []string) error {
		if program != filepath.Join(target, "store", item, "bin/nix-daemon") || len(args) != 1 || args[0] != program {
			t.Fatalf("daemon: %q %v", program, args)
		}
		return called
	}
	if err := startNix(persist, target, seed, func(string, string, string, uintptr, string) error {
		return refused
	}, replace); !errors.Is(err, refused) {
		t.Fatalf("esperava falha de montagem: %v", err)
	}
	if err := startNix(persist, target, seed, mount, replace); !errors.Is(err, called) {
		t.Fatalf("seed: %v", err)
	}
	if data, err := os.ReadFile(marker); err != nil || string(data) != "ok\n" {
		t.Fatalf("registro: %s %v", data, err)
	}
	gcRoot, err := os.Readlink(filepath.Join(target, "var/nix/gcroots/melkor", item))
	if err != nil || gcRoot != runtime {
		t.Fatalf("raiz do GC: %q %v", gcRoot, err)
	}
	if err := startNix(persist, target, seed, mount, replace); !errors.Is(err, called) {
		t.Fatalf("reinício: %v", err)
	}
	for _, test := range []struct{ contents, message string }{
		{"../fora\n", "entrada inválida"},
		{"", "runtime Nix ausente"},
		{runtime + "\n/nix/store/0123456789abcdfghijklmnpqrsvwxyz-faltando\n", "copiar"},
	} {
		write(manifest, test.contents, 0o644)
		if err := startNix(persist, target, seed, mount, replace); err == nil || !strings.Contains(err.Error(), test.message) {
			t.Fatalf("manifesto %q: %v", test.contents, err)
		}
	}
	if err := os.Chmod(filepath.Join(persist, "nix"), 0o777); err != nil {
		t.Fatal(err)
	}
	if err := startNix(persist, target, seed, mount, replace); err == nil || !strings.Contains(err.Error(), "permissões inválidas") {
		t.Fatalf("store gravável: %v", err)
	}
}
