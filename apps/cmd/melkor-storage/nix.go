package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

var storePath = regexp.MustCompile(`^/nix/store/[0-9a-z]{32}-[a-zA-Z0-9+._?=-]+$`)

func startNix(persist, mountpoint, seed string, mount func(string, string, string, uintptr, string) error, replace func(string, []string, []string) error) error {
	source := filepath.Join(persist, "nix")
	for _, dir := range []string{persist, mountpoint, source} {
		if err := nixDirectory(dir); err != nil {
			return err
		}
	}
	sourceInfo, err := os.Stat(source)
	if err != nil {
		return err
	}
	mountInfo, err := os.Stat(mountpoint)
	if err != nil {
		return err
	}
	if !os.SameFile(sourceInfo, mountInfo) {
		if err := mount(source, mountpoint, "", syscall.MS_BIND, ""); err != nil {
			return fmt.Errorf("montar o store do Nix: %w", err)
		}
	}
	registration, err := os.Open(filepath.Join(seed, "registration"))
	if err != nil {
		return err
	}
	defer registration.Close()
	runtimePath, err := os.ReadFile(filepath.Join(seed, "runtime-path"))
	if err != nil {
		return err
	}
	runtime := strings.TrimSpace(string(runtimePath))
	if !storePath.MatchString(runtime) {
		return errors.New("caminho inválido do runtime Nix")
	}
	store := filepath.Join(mountpoint, "store")
	if err := nixDirectory(store); err != nil {
		return err
	}
	paths, err := os.ReadFile(filepath.Join(seed, "store-paths"))
	if err != nil {
		return err
	}
	entries := strings.Fields(string(paths))
	found := false
	for _, path := range entries {
		if !storePath.MatchString(path) {
			return fmt.Errorf("entrada inválida no store do Nix: %q", path)
		}
		found = found || path == runtime
	}
	if !found {
		return errors.New("runtime Nix ausente do manifesto")
	}
	for _, path := range entries {
		if err := seedNixPath(store, filepath.Join(seed, "store"), filepath.Base(path)); err != nil {
			return err
		}
	}
	bin := filepath.Join(store, filepath.Base(runtime), "bin")
	storeTool := filepath.Join(bin, "nix-store")
	verify := exec.Command(storeTool, append([]string{"--check-validity"}, entries...)...)
	verify.Env = append(os.Environ(), "NIX_REMOTE=local")
	if verify.Run() != nil {
		load := exec.Command(storeTool, "--load-db")
		load.Env = verify.Env
		load.Stdin, load.Stdout, load.Stderr = registration, os.Stdout, os.Stderr
		if err := load.Run(); err != nil {
			return fmt.Errorf("registrar o runtime Nix: %w", err)
		}
	}
	gcRoot := filepath.Join(mountpoint, "var/nix/gcroots/melkor")
	if err := os.MkdirAll(gcRoot, 0o755); err != nil {
		return err
	}
	if err := os.Symlink(runtime, filepath.Join(gcRoot, filepath.Base(runtime))); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	daemon := filepath.Join(bin, "nix-daemon")
	return replace(daemon, []string{daemon}, os.Environ())
}

func nixDirectory(path string) error {
	if err := os.Mkdir(path, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode().Perm()&0o022 != 0 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		return fmt.Errorf("diretório Nix com proprietário, tipo ou permissões inválidas: %s", path)
	}
	return nil
}

func seedNixPath(store, seed, name string) error {
	target := filepath.Join(store, name)
	if _, err := os.Lstat(target); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	temporary, err := os.MkdirTemp(store, ".melkor-nix-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temporary)
	staged := filepath.Join(temporary, name)
	copyPath := exec.Command("/bin/cp", "-a", "--", filepath.Join(seed, name), staged)
	copyPath.Stderr = os.Stderr
	if err := copyPath.Run(); err != nil {
		return fmt.Errorf("copiar %s para o store do Nix: %w", name, err)
	}
	return os.Rename(staged, target)
}
