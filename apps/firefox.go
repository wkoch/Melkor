package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const firefoxLauncher = "/usr/bin/melkor-firefox"
const firefoxProgram = "usr/bin/firefox-esr"

func importFirefox(profile string, args []string, prepare func(string, string) error) error {
	if len(args) != 3 || !packageHashPattern.MatchString(args[1]) || !packageFieldPattern.MatchString(args[2]) {
		return errors.New("Uso: melkor importar-firefox <arquivo.squashfs> <sha256> <versão>")
	}
	source, hash, version := args[0], args[1], args[2]
	_, err := changeProfile(profile, func(packages map[string]installed) (profileActions, error) {
		previous, exists := packages["firefox"]
		if exists && previous.FirefoxSHA == "" {
			return nil, errors.New("firefox já está instalado no perfil por outro método")
		}
		if err := stageFirefox(profile, source, hash, prepare); err != nil {
			return nil, err
		}
		if previous.FirefoxSHA == hash && previous.Version == version {
			return nil, nil
		}
		packages["firefox"] = installed{Version: version, FirefoxSHA: hash, Files: []string{}}
		return profileActions{"firefox": nil}, nil
	})
	return err
}

func stageFirefox(profile, source, hash string, prepare func(string, string) error) error {
	store := filepath.Join(profile, "firefox")
	if err := os.MkdirAll(store, 0o700); err != nil {
		return err
	}
	pending, err := os.MkdirTemp(store, ".candidata-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(pending)
	archive := filepath.Join(pending, "firefox.squashfs")
	digest, err := stagePackageFile(source, archive, maxSourceBytes)
	if err != nil {
		return err
	}
	if digest != hash {
		return errors.New("SHA-256 da camada do Firefox divergente")
	}
	target := filepath.Join(store, hash)
	if _, err := firefoxRuntime(profile, hash); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	root := filepath.Join(pending, "root")
	if err := prepare(archive, root); err != nil {
		return err
	}
	if err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.Type()&os.ModeSymlink != 0 {
			return err
		}
		if !entry.IsDir() && !entry.Type().IsRegular() {
			return fmt.Errorf("tipo de arquivo inválido na camada: %s", path)
		}
		return syncDir(path)
	}); err != nil {
		return err
	}
	if err := os.Rename(root, target); err != nil {
		return err
	}
	return syncDir(store)
}

func prepareFirefox(archive, root string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	tools := [][]string{
		{"/usr/bin/unsquashfs", "-processors", "2", "-no-progress", "-no-xattrs", "-strict-errors", "-d", root, archive},
		{"/usr/bin/bwrap", "--unshare-all", "--die-with-parent", "--ro-bind", root, "/", "--dev", "/dev",
			"--proc", "/proc", "--tmpfs", "/tmp", "--clearenv", "--setenv", "HOME", "/tmp",
			"--setenv", "PATH", "/usr/bin:/bin", "/" + firefoxProgram, "--version"},
	}
	for _, argv := range tools {
		cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("validar camada do Firefox com %s: %w", filepath.Base(argv[0]), err)
		}
	}
	return nil
}

func firefoxRuntime(profile, hash string) (string, error) {
	if !packageHashPattern.MatchString(hash) {
		return "", errors.New("identificador inválido da camada do Firefox")
	}
	root := filepath.Join(profile, "firefox", hash)
	info, err := os.Lstat(root)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("a camada do Firefox precisa ser um diretório")
	}
	fs, err := os.OpenRoot(root)
	if err != nil {
		return "", err
	}
	defer fs.Close()
	program, err := fs.Stat(firefoxProgram)
	if err != nil || !program.Mode().IsRegular() || program.Mode().Perm()&0o111 == 0 {
		return "", errors.New("executável da camada do Firefox indisponível")
	}
	return root, nil
}

func firefoxOrigin(profile string, out io.Writer) error {
	_, packages, err := readProfile(profile)
	if err != nil {
		return err
	}
	app := packages["firefox"]
	if app.FirefoxSHA == "" {
		_, err = fmt.Fprintln(out, "firefox: camada de fábrica em /opt/melkor-desktop")
	} else {
		_, err = fmt.Fprintf(out, "firefox %s: camada do perfil (SHA-256 %s)\n", app.Version, app.FirefoxSHA)
	}
	return err
}

func runFirefox(profile, hash string, args []string, replace func(string, []string, []string) error) error {
	root, err := firefoxRuntime(profile, hash)
	if err != nil {
		return err
	}
	env := slices.DeleteFunc(os.Environ(), func(entry string) bool {
		return strings.HasPrefix(entry, "MELKOR_FIREFOX_RUNTIME=")
	})
	return replace(firefoxLauncher, append([]string{firefoxLauncher}, args...), append(env, "MELKOR_FIREFOX_RUNTIME="+root))
}
