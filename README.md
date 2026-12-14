# ArchStack

CLI untuk mengelola development tools di Arch Linux. Mode TUI interaktif + subcommand langsung.

## Instalasi

**One-liner:**
```bash
curl -fsSL https://raw.githubusercontent.com/syamsulsariphidayat7/archstack/main/scripts/install.sh | bash
```

**Manual (Go toolchain):**
```bash
go install github.com/syamsulsariphidayat7/archstack@latest
```

## Penggunaan

**Mode interaktif (TUI):**
```bash
archstack
```
Navigasi panah ↑/↓, Enter untuk aksi, q/Esc keluar.

**Mode command langsung:**
```bash
archstack list                    # Daftar semua tool
archstack status                  # Status semua tool
archstack status nginx            # Status tool tertentu
archstack search database         # Cari tool
archstack install nginx           # Instal tool
archstack install php node redis  # Instal beberapa tool sekaligus
archstack uninstall nginx         # Hapus tool
archstack run postgres            # Jalankan service tool
archstack stop postgres           # Hentikan service tool
archstack setup postgres          # Setup satu kali (initdb) sebelum run pertama
archstack install omniroute       # Daftarkan autostart service (binary sudah ada)
archstack install 9router         # Autostart 9Router di port 20129 (127.0.0.1)
archstack status omniroute        # Detail service + linger + health
archstack upgrade                 # Perbarui archstack
archstack version                 # Tampilkan versi
archstack web                     # Web UI lokal di http://127.0.0.1:8090
```

**Mode Web UI:**
```bash
archstack web                          # http://127.0.0.1:8090
archstack web --addr 127.0.0.1:9000    # ganti port (tetap localhost)
```
Halaman web untuk list/cari tool dan aksi install/uninstall/run/stop dengan
log proses langsung di sidebar. Server hanya menerima alamat loopback —
UI ini setara akses root, jangan pernah diekspos ke jaringan. Aksi yang
butuh sudo meminta password lewat modal (tidak disimpan); aksi berjalan
satu per satu karena pacman mengunci database.

**Autostart sebagai service (opsional):**
```bash
archstack install archstack-web   # daftarkan user service + linger
archstack status archstack-web
```
Web UI jalan otomatis setelah boot (user service, tanpa sudo) dan muncul
sebagai kartu `archstack-web` di dashboard/TUI. Server melapor `READY` +
watchdog ke systemd (`sd_notify`) karena unitnya bertipe `notify`.
Catatan: Stop dari dashboard mematikan dashboard itu sendiri —
menyalakannya lagi lewat terminal: `archstack run archstack-web`.

## Menambah Tool Baru

Edit `internal/registry/registry.go`, tambah entri ke `defaultTools`:

```go
{
    Name: "namatool", Pkg: "namapackage", From: SourcePacman,
    Binary: "namabinary", Service: "namaservice",
    Desc: "Deskripsi tool",
},
```

Semua tool langsung install tanpa tanya.

Sebagian kecil tool butuh **setup satu kali** sesudah install sebelum
service-nya bisa start pertama kali — saat ini `postgres` (`initdb`) dan
`mariadb` (`mariadb-install-db`). Jalankan `archstack setup <tool>` (atau
tombol **Setup** di Web UI); perintahnya idempotent — ditandai berkas
penanda di direktori data, jadi aman dipanggil ulang dan akan no-op.
`run` menolak start dengan pesan yang mengarahkan ke setup bila langkah
ini belum dilakukan. Kredensial (user/database/password) tidak dikelola
archstack.

### Tool service-only

Untuk tool yang binary-nya dipasang di luar archstack (npm global, dsb) dan
hanya perlu autostart service, gunakan `SourceServiceOnly` + user service:

```go
{
    Name: "omniroute", From: SourceServiceOnly, Binary: "omniroute",
    Service: "omniroute", ServiceScope: ServiceUser, Linger: true,
    PidFile:   "~/.omniroute/server/.pid",
    HealthURL: "http://127.0.0.1:20128/api/health",
    Desc:      "OmniRoute AI proxy router — autostart service (binary manual)",
},
```

Entri serupa: `9router` (port 20129, `127.0.0.1`, `ServiceType: "simple"`)
dan `archstack-web` (dashboard archstack sendiri).

- `install` → tulis `~/.config/systemd/user/<service>.service` (backup bila sudah
  ada dan isinya beda), `enable --now`, `enable-linger`, lalu health check.
- `uninstall` → `disable --now` + hapus unit; **binary dan data tidak disentuh**.
- `PidFile` mendeteksi instance manual yang masih memakai port yang sama;
  install ditolak dengan instruksi berhenti (`ManualStopHint`, mis.
  `omniroute stop`) atau `kill <pid>` bila tool tidak punya subcommand stop.
  Mendukung angka polos maupun objek JSON (`pid`/`cliPid`/`serverPid`, mis.
  `~/.9router/launcher.pid`). Sebagai jaring kedua, port dari `HealthURL` juga
  dicek — menangkap instance manual yang belum sempat menulis file PID.
- Binary dicari di `PATH` lalu `~/.npm-global/bin`, `~/.local/bin`, `~/.bun/bin`,
  `~/.deno/bin`, `/usr/local/bin`.
- `ServiceType` default `notify` (unit foreground + `WatchdogSec`). Untuk app
  yang tidak mengirim `sd_notify` (mis. `9router`), isi `"simple"` — unit tanpa
  `NotifyAccess`/`WatchdogSec`, siap-tidaknya dicek lewat `HealthURL`.
- `HealthTimeoutSec` menaikkan batas tunggu health check saat install (default
  30 detik); dipakai `9router` (90 detik) karena start pertamanya bisa lama.

## Build Manual

```bash
git clone https://github.com/syamsulsariphidayat7/archstack.git
cd archstack
go build -ldflags "-X github.com/syamsulsariphidayat7/archstack/internal/cli.Version=v0.5.0" -o archstack .
sudo cp archstack /usr/local/bin/
```

## Lisensi

MIT
