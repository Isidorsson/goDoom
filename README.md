# Terminal Doom

A Doom-inspired raycasting game that runs entirely in your terminal, written in Go.

![Terminal Doom](https://img.shields.io/badge/Go-1.19+-00ADD8?style=flat&logo=go)

## Features

- **True raycasting engine** - Same rendering technique used in Wolfenstein 3D and Doom
- **24-bit RGB colors** - Smooth gradients and authentic Doom color palette
- **Double vertical resolution** - Uses Unicode half-blocks for crisp visuals
- **Enemies** - Demon-like creatures that hunt you down
- **Shooting mechanics** - Muzzle flash, recoil animation, and hit detection
- **Gun sway** - Weapon bobs realistically when walking
- **Minimap** - Top-right corner shows your position and nearby enemies
- **60 FPS target** - Smooth gameplay

## Requirements

- Go 1.19 or higher
- A terminal with:
  - Unicode support (for block characters)
  - 24-bit color support (most modern terminals)
  - Minimum 120x45 character size recommended

## Installation

### 1. Install Go

**Arch Linux:**
```bash
sudo pacman -S go
```

**Ubuntu/Debian:**
```bash
sudo apt install golang-go
```

**macOS:**
```bash
brew install go
```

**Windows:**
Download from [go.dev/dl](https://go.dev/dl/)

### 2. Clone and Build

```bash
# Navigate to the project directory
cd goDoom

# Initialize the module (if not already done)
go mod init goDoom

# Download dependencies
go mod tidy

# Build the game
go build -o terminal-doom main.go
```

## Running the Game

```bash
./terminal-doom
```

On Windows:
```bash
terminal-doom.exe
```

## Controls

| Key | Action |
|-----|--------|
| `W` | Move forward |
| `S` | Move backward |
| `A` | Rotate left |
| `D` | Rotate right |
| `SPACE` or `F` | Shoot |
| `Q` or `ESC` | Quit |

## Gameplay

- Navigate through the maze-like map
- Find and shoot the red demons before they reach you
- Each demon takes 3 hits to kill
- Enemies flash white when hit
- Track your kills and ammo in the status bar
- Use the minimap to locate enemies (red dots)

## Project Structure

```
goDoom/
├── main.go          # Main game code
├── go.mod           # Go module file
├── go.sum           # Dependency checksums
├── terminal-doom    # Compiled binary
└── README.md        # This file
```

## Technical Details

- **Raycasting**: Uses DDA (Digital Differential Analysis) algorithm
- **Rendering**: Half-block technique (`▀`) with separate foreground/background colors
- **Input**: Raw terminal mode for real-time keyboard input
- **Sprites**: Procedurally generated enemy sprites with distance-based scaling
- **Depth buffer**: Proper sprite occlusion behind walls

## Troubleshooting

**Game looks corrupted or wrong colors:**
- Ensure your terminal supports 24-bit colors
- Try a different terminal emulator (kitty, alacritty, iTerm2, Windows Terminal)

**Input feels laggy:**
- This is normal in some terminals; the game targets 60 FPS

**Screen too small:**
- Resize your terminal to at least 120 columns x 45 rows

## License

MIT License - Feel free to modify and distribute.

## Credits

Inspired by id Software's DOOM (1993) and the countless terminal-based game projects in the community.
