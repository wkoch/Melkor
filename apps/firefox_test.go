package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
)

func TestFirefoxAtivaValidaEVoltaSemMexerNosDados(t *testing.T) {
	profile := t.TempDir()
	source := filepath.Join(t.TempDir(), "firefox.squashfs")
	hash := func(mark string) string {
		t.Helper()
		if err := os.WriteFile(source, []byte(mark), 0o600); err != nil {
			t.Fatal(err)
		}
		return fmt.Sprintf("%x", sha256.Sum256([]byte(mark)))
	}
	installs := 0
	prepare := func(archive, root string) error {
		installs++
		binary := filepath.Join(root, firefoxProgram)
		if err := os.MkdirAll(filepath.Dir(binary), 0o755); err != nil {
			return err
		}
		data, err := os.ReadFile(archive)
		if err != nil {
			return err
		}
		if string(data) == "quebrado" {
			return errors.New("teste de execução falhou")
		}
		return os.WriteFile(binary, data, 0o755)
	}
	active := func() string {
		t.Helper()
		dir, _, err := readProfile(profile)
		if err != nil {
			t.Fatal(err)
		}
		return dir
	}
	origin := func(want string) {
		t.Helper()
		var out bytes.Buffer
		if err := firefoxOrigin(profile, &out); err != nil || !strings.Contains(out.String(), want) {
			t.Fatalf("origem = %q, erro = %v, esperava %q", out.String(), err, want)
		}
	}

	origin("camada de fábrica")
	first := hash("primeiro")
	if err := importFirefox(profile, []string{source, first, "1"}, prepare); err != nil {
		t.Fatal(err)
	}
	dir := active()
	origin("firefox 1: camada do perfil (SHA-256 " + first + ")")
	if err := importFirefox(profile, []string{source, first, "1"}, prepare); err != nil || active() != dir || installs != 1 {
		t.Fatalf("a mesma camada precisa ser reaproveitada: %v, preparações = %d", err, installs)
	}
	if err := importFirefox(profile, []string{source, strings.Repeat("a", 64), "2"}, prepare); err == nil || active() != dir {
		t.Fatal("hash divergente alterou o perfil")
	}
	if err := importFirefox(profile, []string{source, hash("quebrado"), "2"}, prepare); err == nil || active() != dir {
		t.Fatal("falha na preparação alterou o perfil")
	}
	data := filepath.Join(t.TempDir(), "preferencias")
	if err := os.WriteFile(data, []byte("documento"), 0o600); err != nil {
		t.Fatal(err)
	}
	second := hash("segundo")
	if err := importFirefox(profile, []string{source, second, "2"}, prepare); err != nil {
		t.Fatal(err)
	}
	newDir := active()
	if newDir == dir {
		t.Fatal("a segunda camada não foi ativada")
	}
	origin(second)
	if err := update(profile, "", nil); err != nil || active() != newDir {
		t.Fatalf("atualização do catálogo alterou aplicativo importado: %v", err)
	}
	if err := removeFromProfile(profile, "firefox"); err != nil {
		t.Fatal(err)
	}
	origin("camada de fábrica")
	if err := restoreGeneration(profile, filepath.Base(dir), nil); err != nil || active() != dir {
		t.Fatalf("retorno da primeira camada falhou: %v", err)
	}
	origin(first)
	if err := runFirefox(profile, first, []string{"--version"}, func(program string, argv, env []string) error {
		if program != firefoxLauncher || !slices.Equal(argv, []string{firefoxLauncher, "--version"}) ||
			!slices.Contains(env, "MELKOR_FIREFOX_RUNTIME="+filepath.Join(profile, "firefox", first)) {
			t.Fatalf("execução não selecionou a camada de %s", first)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(data); err != nil || string(got) != "documento" {
		t.Fatalf("dados externos ao perfil alterados: %q, %v", got, err)
	}
	if err := os.RemoveAll(filepath.Join(profile, "firefox", second)); err != nil {
		t.Fatal(err)
	}
	if err := restoreGeneration(profile, filepath.Base(newDir), nil); err == nil || active() != dir {
		t.Fatal("retorno com camada ausente alterou a geração ativa")
	}
}

func TestFirefoxRecusaArquivosEManifestosInvalidos(t *testing.T) {
	profile := t.TempDir()
	t.Setenv("MELKOR_PERFIL", profile)
	if err := run([]string{"importar-firefox", "sem-arquivo"}, nil); err == nil {
		t.Fatal("o CLI aceitou importação sem hash e versão")
	}
	if err := run([]string{"origem", "firefox"}, nil); err != nil {
		t.Fatal(err)
	}
	if err := prepareFirefox(filepath.Join(profile, "arquivo-ausente"), filepath.Join(profile, "root")); err == nil {
		t.Fatal("a preparação aceitou uma camada ausente")
	}
	if err := runFirefox(profile, "../inválido", nil, nil); err == nil {
		t.Fatal("a execução aceitou um identificador de camada inválido")
	}
	source := filepath.Join(profile, "firefox.squashfs")
	if err := os.WriteFile(source, []byte("camada"), 0o600); err != nil {
		t.Fatal(err)
	}
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte("camada")))
	prepare := func(_, root string) error {
		if err := os.Mkdir(root, 0o700); err != nil {
			return err
		}
		return syscall.Mkfifo(filepath.Join(root, "canal"), 0o600)
	}
	if err := importFirefox(profile, []string{source, hash, "1"}, prepare); err == nil ||
		!strings.Contains(err.Error(), "tipo de arquivo inválido") {
		t.Fatalf("a importação deveria recusar o FIFO: %v", err)
	}
	if err := os.WriteFile(filepath.Join(profile, "firefox", hash), []byte("inesperado"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := firefoxRuntime(profile, hash); err == nil {
		t.Fatal("um arquivo regular ocupou o lugar do diretório da camada")
	}
	if err := os.Symlink("geracoes/../../../invalida", filepath.Join(profile, "atual")); err != nil {
		t.Fatal(err)
	}
	if err := firefoxOrigin(profile, &bytes.Buffer{}); err == nil {
		t.Fatal("a consulta de origem aceitou um link de geração inválido")
	}
}
