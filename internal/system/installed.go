package system

import (
	"os/exec"

	"github.com/syamsulsariphidayat7/archstack/internal/registry"
)

// InstalledStatus melaporkan apakah tool dianggap terpasang oleh archstack.
//
// Untuk tool service-only, archstack tidak memasang binary, jadi "terpasang"
// berarti unit service sudah terdaftar ATAU binary-nya ketemu. Binary dicari
// lewat ResolveBinary sehingga direktori non-PATH (mis. ~/.npm-global/bin)
// tetap terdeteksi — ini yang membuat status omniroute konsisten dengan blok
// Detail-nya.
//
// Untuk tool biasa, semantiknya sama dengan IsInstalled(binary, pkg).
func InstalledStatus(t *registry.Tool) bool {
	return InstalledStatusWith(t, IsInstalled(t.Binary, t.Pkg))
}

// InstalledStatusWith sama seperti InstalledStatus, tetapi memakai hasil query
// paket yang sudah diketahui pemanggil. Dipakai TUI agar tidak memanggil
// pacman per tool saat menyusun snapshot state.
func InstalledStatusWith(t *registry.Tool, pkgInstalled bool) bool {
	if t.IsServiceOnly() {
		return serviceOnlyInstalled(userUnitExists(t.Service), binaryResolvable(t.Binary))
	}
	if pkgInstalled {
		return true
	}
	if t.Binary == "" {
		return false
	}
	_, err := exec.LookPath(t.Binary)
	return err == nil
}

// serviceOnlyInstalled adalah inti logika yang murni agar mudah diuji tanpa
// systemctl/filesystem.
func serviceOnlyInstalled(unitExists, binaryFound bool) bool {
	return unitExists || binaryFound
}

func userUnitExists(service string) bool {
	if service == "" {
		return false
	}
	return UserUnitExists(service)
}

func binaryResolvable(name string) bool {
	if name == "" {
		return false
	}
	_, err := ResolveBinary(name)
	return err == nil
}
