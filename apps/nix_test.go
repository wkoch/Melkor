package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestNixProfileCommands(t *testing.T) {
	profile := filepath.Join(t.TempDir(), "perfil")
	t.Setenv("MELKOR_PERFIL", profile)
	t.Setenv("MELKOR_CATALOGO", t.TempDir())
	nixProfile := filepath.Join(profile, "nix-profile")
	var commands [][]string
	nix := nixApps{catalog: "/catalogo", run: func(args []string) error {
		commands = append(commands, slices.Clone(args))
		return nil
	}}
	run := func(args ...string) error { return runWithNix(args, nil, nix) }
	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"atualizar"}, ""},
		{[]string{"voltar", "nix:1"}, "perfil Nix indisponível"},
		{[]string{"voltar", "nix:0"}, "geração Nix inválida"},
		{[]string{"instalar", "nushell", "--nativo"}, "receita ausente"},
		{[]string{"instalar", "../fora"}, "inválido"},
		{[]string{"instalar", "nushell"}, ""},
		{[]string{"instalar", "firefox"}, ""},
	} {
		err := run(test.args...)
		if err == nil && test.want != "" || err != nil && (test.want == "" || !strings.Contains(err.Error(), test.want)) {
			t.Fatalf("%v: %v, esperado %q", test.args, err, test.want)
		}
	}
	bin := filepath.Join(nixProfile, "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"nu", "firefox"} {
		if err := os.WriteFile(filepath.Join(bin, name), nil, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"atualizar"}, {"geracoes"}, {"remover", "firefox"}, {"voltar", "nix:2"}} {
		if err := run(args...); err != nil {
			t.Fatal(args, err)
		}
	}
	want := [][]string{
		{"install", "--no-update-lock-file", "path:/catalogo#nushell"},
		{"install", "--no-update-lock-file", "path:/catalogo#firefox"},
		{"upgrade", "--all", "--no-update-lock-file"},
		{"history"},
		{"remove", "firefox"},
		{"rollback", "--to", "2"},
	}
	if len(commands) != len(want) {
		t.Fatalf("comandos: %v", commands)
	}
	for i, expected := range want {
		argv := append([]string{"profile", expected[0], "--profile", nixProfile}, expected[1:]...)
		if !slices.Equal(commands[i], argv) {
			t.Fatalf("comando: %v, esperado %v", commands[i], argv)
		}
	}
	for _, test := range []struct{ command, name, file string }{
		{"executar", "firefox", "firefox"}, {"shell", "-v", "nu"},
	} {
		called := errors.New("exec")
		replace := func(program string, argv, env []string) error {
			if program != filepath.Join(bin, test.file) || argv[0] != program {
				t.Fatalf("programa: %s %v", program, argv)
			}
			return called
		}
		if err := runWithNix([]string{test.command, test.name}, replace, nix); !errors.Is(err, called) {
			t.Fatalf("sessão: %v", err)
		}
	}
}
