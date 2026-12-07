package system

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/syamsulsariphidayat7/archstack/internal/registry"
)

func TestServiceOnlyInstalled(t *testing.T) {
	cases := []struct {
		name        string
		unitExists  bool
		binaryFound bool
		want        bool
	}{
		{"unit ada", true, false, true},
		{"binary ketemu di luar PATH", false, true, true},
		{"keduanya ada", true, true, true},
		{"tidak ada keduanya", false, false, false},
	}
	for _, c := range cases {
		if got := serviceOnlyInstalled(c.unitExists, c.binaryFound); got != c.want {
			t.Errorf("%s: serviceOnlyInstalled(%v, %v) = %v, want %v",
				c.name, c.unitExists, c.binaryFound, got, c.want)
		}
	}
}

// isolasiHome menyiapkan HOME + XDG_CONFIG_HOME + PATH kosong agar helper
// tidak melihat binary/unit nyata milik mesin uji.
func isolasiHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	return home
}

func tulisUnit(t *testing.T, service string) {
	t.Helper()
	path := UserUnitPath(service)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("[Unit]\nDescription=test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestInstalledStatusServiceOnlyUnit(t *testing.T) {
	isolasiHome(t)
	tool := &registry.Tool{
		Name: "contoh-svc", From: registry.SourceServiceOnly,
		Binary: "contoh-binary-tidak-ada", Service: "contoh-svc",
	}
	if InstalledStatusWith(tool, false) {
		t.Error("tanpa unit dan tanpa binary harus false")
	}
	tulisUnit(t, "contoh-svc")
	if !InstalledStatusWith(tool, false) {
		t.Error("unit terdaftar harus dianggap terpasang (pkgInstalled diabaikan)")
	}
}

func TestInstalledStatusServiceOnlyBinaryOutsidePath(t *testing.T) {
	home := isolasiHome(t)
	tool := &registry.Tool{
		Name: "contoh-svc", From: registry.SourceServiceOnly,
		Binary: "contoh-npm-bin", Service: "contoh-svc",
	}

	// Binary hanya ada di ~/.npm-global/bin (tidak masuk PATH).
	binDir := filepath.Join(home, ".npm-global", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "contoh-npm-bin"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	if !InstalledStatusWith(tool, false) {
		t.Error("binary di ~/.npm-global/bin harus terdeteksi lewat ResolveBinary")
	}
}

func TestInstalledStatusBiasa(t *testing.T) {
	isolasiHome(t)
	tool := &registry.Tool{Name: "php", Pkg: "php", From: registry.SourcePacman, Binary: "php"}

	if !InstalledStatusWith(tool, true) {
		t.Error("paket terpasang harus true")
	}
	if InstalledStatusWith(tool, false) {
		t.Error("paket tidak terpasang dan binary tidak ada harus false")
	}

	// Binary ada di PATH walau paket tidak terpasang.
	binDir := t.TempDir()
	t.Setenv("PATH", binDir)
	if err := os.WriteFile(filepath.Join(binDir, "php"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !InstalledStatusWith(tool, false) {
		t.Error("binary di PATH harus true")
	}

	// Tool tanpa binary dan tanpa paket.
	pkgOnly := &registry.Tool{Name: "kosong", From: registry.SourcePacman}
	if InstalledStatusWith(pkgOnly, false) {
		t.Error("tool tanpa binary/paket harus false")
	}
}
