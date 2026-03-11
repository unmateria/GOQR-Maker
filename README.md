# makeQR

Standalone QR code generator for Windows. Single .exe, no dependencies, native Win32 GUI. Supports plain text/URL and VCARD contact cards.

**Generador de codigos QR standalone para Windows.** Un solo .exe, sin dependencias, GUI nativa Win32. Soporta texto/URL y tarjetas de contacto VCARD.

---

## Screenshots / Capturas

```
┌─ makeQR — Generador de QR ──────────────────┐
│                                              │
│  Texto / URL:                                │
│  ┌────────────────────────────────────────┐  │
│  │ https://example.com                    │  │
│  │                                        │  │
│  └────────────────────────────────────────┘  │
│                                              │
│  Resolucion: [500 ▼]  [VCARD...] [Generar QR]│
│                                [Guardar Como]│
│         ┌──────────────────┐                 │
│         │  ██ ██ █ ██ ██   │                 │
│         │  █    ██    █    │                 │
│         │  █ ██ █  ██ █    │                 │
│         │  ██ ██ █ ██ ██   │                 │
│         └──────────────────┘                 │
└──────────────────────────────────────────────┘
```

---

## Features / Caracteristicas

### English

- **Text/URL mode** — Type or paste any text and generate a QR code instantly
- **VCARD mode** — Fill in name, phone, email, company, and address to generate a contact QR card. Scan it with any phone to add the contact
- **Resolutions** — 200, 300, 500, 800, 1000, or 2000 px
- **Live preview** — See the QR in the window before saving
- **Save as PNG** — Native Windows file dialog
- **CLI mode** — Use from scripts or batch files without opening the GUI
- **Tiny** — ~3 MB executable, no runtime dependencies
- **Portable** — Single .exe, no installation needed

### Español

- **Modo texto/URL** — Escribe o pega cualquier texto y genera un codigo QR al instante
- **Modo VCARD** — Rellena nombre, telefono, email, empresa y direccion para generar una tarjeta de contacto QR. Escanea con el movil para añadir el contacto
- **Resoluciones** — 200, 300, 500, 800, 1000 o 2000 px
- **Preview en vivo** — Ve el QR en la ventana antes de guardar
- **Guardar como PNG** — Dialogo nativo de Windows
- **Modo CLI** — Usa desde scripts o archivos batch sin abrir la GUI
- **Ligero** — ~3 MB de ejecutable, sin dependencias en runtime
- **Portable** — Un solo .exe, no necesita instalacion

---

## Usage / Uso

### GUI

Double-click `makeQR.exe`. No arguments needed.

Doble-click en `makeQR.exe`. Sin argumentos.

### CLI

```bash
makeQR.exe <text> <output.png> [size]
```

| Argument | Description / Descripcion |
|---|---|
| `text` | Text or URL to encode / Texto o URL a codificar |
| `output.png` | Output file path / Ruta del archivo de salida |
| `size` | Resolution in pixels (default: 500) / Resolucion en pixeles (default: 500) |

**Examples / Ejemplos:**

```bash
# Simple URL
makeQR.exe "https://example.com" "mi_qr.png"

# With custom resolution / Con resolucion personalizada
makeQR.exe "https://example.com" "mi_qr.png" 1000

# VCARD from CLI / VCARD desde CLI
makeQR.exe "BEGIN:VCARD
VERSION:3.0
FN:Juan Garcia
TEL:+34612345678
EMAIL:juan@ejemplo.com
ORG:Mi Empresa
END:VCARD" "contacto.png" 800
```

---

## Build / Compilar

Requires Go 1.21+ and MinGW-w64 (for CGO/Win32).

Requiere Go 1.21+ y MinGW-w64 (para CGO/Win32).

```bash
go build -ldflags "-H windowsgui" -o makeQR.exe .
```

The `-H windowsgui` flag prevents a console window from appearing when launched via double-click.

El flag `-H windowsgui` evita que aparezca ventana de consola al lanzar con doble-click.

---

## Project Structure / Estructura

```
makeQR/
├── main.go    # Entry point: CLI vs GUI routing
├── gui.go     # Win32 native window (syscall)
├── qr.go      # QR generation (go-qrcode wrapper)
├── vcard.go   # VCARD 3.0 string builder
├── go.mod
└── go.sum
```

---

## Dependencies / Dependencias

| Package | Purpose |
|---|---|
| [skip2/go-qrcode](https://github.com/skip2/go-qrcode) | QR code PNG generation |

GUI uses Win32 API directly via `syscall` — no GUI framework needed.

La GUI usa la API Win32 directamente via `syscall` — no necesita framework de GUI.

---

## License / Licencia

MIT
