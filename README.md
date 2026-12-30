# DirPipe

A command-line tool for creating standardized directory structures for VFX/animation pipeline assets and shots.

## Installation

Download the latest binary for your platform from the [Releases](https://github.com/byvfx/dirpipe/releases) page.

- `dirpipe-windows-amd64.exe` - Windows
- `dirpipe-linux-amd64` - Linux
- `dirpipe-darwin-amd64` - macOS (Intel)
- `dirpipe-darwin-arm64` - macOS (Apple Silicon)

## Usage

### Create an Asset

```bash
dirpipe asset create <name>
```

Creates the following structure under `assets/<name>/`:

```text
assets/<name>/
    work/
        model/
        texture/
        rig/
        lookdev/
    publish/
        model/v001/
        texture/v001/
        rig/v001/
        lookdev/v001/
    ref/
    notes/
```

### Create a Shot

```bash
dirpipe shot create <name>
```

Shot names must follow the format `sh###` (e.g., `sh001`, `sh042`).

Creates the following structure under `shots/<name>/`:

```text
shots/<name>/
    plates/
        source/
        working/
        matchmove/
    ref/
    work/
        matchmove/
        layout/
        anim/
        fx/
        cloth/
        crowd/
        lighting/
        comp/
    publish/
        camera/v001/
        anim/v001/
        fx/v001/
        lighting/v001/
        comp/v001/
    renders/
        anim/
        fx/
        lighting/
        comp/
    notes/
```

## Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--root` | `-r` | Base directory for creating structures (default: current directory) |
| `--quiet` | `-q` | Suppress per-directory output |

## Examples

```bash
dirpipe asset create hero_robot
dirpipe shot create sh001
dirpipe asset create my_prop --root /projects/myshow
dirpipe shot create sh042 -q
```

## Building from Source

Requires Go 1.21 or later.

```bash
go build -o dirpipe .
```

## License

[MIT](LICENSE)
