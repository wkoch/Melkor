package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
)

type nixApps struct {
	catalog string
	run     func([]string) error
	root    bool
}

func defaultNixApps() nixApps {
	const catalog = "/usr/share/melkor-nix/catalogo"
	if _, err := os.Stat(filepath.Join(catalog, "flake.nix")); err != nil {
		return nixApps{}
	}
	return nixApps{catalog: catalog, run: runNix, root: os.Geteuid() == 0}
}

func runNix(args []string) error {
	if os.Geteuid() == 0 {
		return errors.New("use o perfil Nix em uma sessão de usuário comum")
	}
	cmd := exec.Command("/usr/bin/nix", args...)
	cmd.Env = append(os.Environ(), "NIX_REMOTE=daemon")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func nixProgram(name string) string {
	switch name {
	case "nushell":
		return "nu"
	case "firefox":
		return "firefox"
	default:
		return ""
	}
}

func (nix nixApps) executable(profile, name string) string {
	program := nixProgram(name)
	if nix.catalog == "" || program == "" || nix.root {
		return ""
	}
	path := filepath.Join(profile, "nix-profile/bin", program)
	if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0 {
		return path
	}
	return ""
}

func (nix nixApps) hasProfile(profile string) bool {
	if nix.catalog == "" {
		return false
	}
	_, err := os.Lstat(filepath.Join(profile, "nix-profile"))
	return err == nil
}

func (nix nixApps) install(profile, name string) error {
	if err := os.MkdirAll(profile, 0o700); err != nil {
		return err
	}
	return nix.command(profile, "install", "--no-update-lock-file", "path:"+nix.catalog+"#"+name)
}

func (nix nixApps) rollback(profile, generation string) error {
	if number, err := strconv.ParseUint(generation, 10, 32); err != nil || number == 0 {
		return fmt.Errorf("geração Nix inválida: %q", generation)
	}
	if !nix.hasProfile(profile) {
		return errors.New("perfil Nix indisponível")
	}
	return nix.command(profile, "rollback", "--to", generation)
}

func (nix nixApps) command(profile, verb string, flags ...string) error {
	args := []string{"profile", verb, "--profile", filepath.Join(profile, "nix-profile")}
	return nix.run(append(args, flags...))
}
