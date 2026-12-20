# raylcat

A work-in-progress transpiler for Scratch 3 (.sb3) projects, translating them to Go code then native machine code.
[Raylib-go](https://github.com/gen2brain/raylib-go) is used for rendering, transpilation logic is written in python, output code is pure Go.
This project has very little testing (consisting of essentially "does it compile my example sb3 correctly"), and development currently happens on Fedora 44, in case that's relevant. Most linux distros should be fine (given that the dependencies are installed), but keep in mind that other platforms are untested (although contributions to fix this are welcome!). Also, it hates empty costume images, boolean inputs to functions, and non-centred rotation centres, so don't use those.

## Requirements

See [gen2brain/raylib-go's requirements section](https://github.com/gen2brain/raylib-go#requirements). Raylcat requires Go 1.22+ and Python 3.12+.

## Installation

```bash
git clone https://github.com/humanoidkiwifruit/raylcat.git
cd raylcat
#See below
```

### Using uv (recommended)

```bash
uv tool install .
```

### Using pip

When installing pip packages on most linux distributions, a virtual environment (venv) must be created to avoid conflicting with system packages.

```bash
python -m venv .venv
source .venv/bin/activate
pip install .
```

### Using pipx

```bash
pipx install .
```

## Usage

```bash
raylcat --help
```

Try to avoid having solid red (255, 0, 0), green (0, 255, 0) or magenta (255, 0, 255) pixels on sprites if you are using collisions, it may interfere.

## TODO

### Features

- Implement broadcasts, clones
- Consider touching-colour blocks (touching sprite and touching mouse pointer are supported)
- Translate the remaining opcodes
- Consider (turbowarp) extensions
- Use a temporary directory as the work dir (don't make useless directories on the user's machine)
- Proper rotation centre handling
- wasm output
- Draw live variable/list view to the screen
- Add sound support
- Properly handle out of bounds / weird values in accessing lists

### Code quality/DX

- Add logging to go code
- Proper error handling
- Increase reliability of reading block arguments. Current system is quite rudimentary
- Create separated interfaces from go generation and parsing to ast
- Add comments!
- Give constants SCREAMING_SNAKE_CASE names
- Improve typing (type all the things)
- Add flag to pretty-print the IR / log it to file
- Uilise clean_name more?
- Add a flag to run the generated code through gofmt for easier reading
- Check actual minimum python version
- Add info about contributing
- Work on block_specs.json
- Relicense as AGPL as we pursue wasm?
- Use correct namingConventions in go code.

## Contributing

I would love help from others, but keep in mind I am an idiot, I don't really know what I'm doing :P
If you find a bug, please follow the usual replication instructions, and include a demo sb3 if possible.
