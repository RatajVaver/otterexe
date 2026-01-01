# otter.exe

[![MIT License](https://img.shields.io/badge/License-MIT-0eab32.svg?labelColor=333&style=flat-square)](https://github.com/RatajVaver/otterexe/blob/main/LICENSE)

The purpose of this minimalistic app is to redirect launch of a Steam game to a different executable file.

Example usage would be playing [MTA:SA](https://multitheftauto.com) with Steam overlay.

You can also provide multiple launch options and choose between them whenever you run the game.

## Usage
1. Download the [latest release](https://github.com/RatajVaver/otterexe/releases/latest/download/otter.exe) (or compile the source code yourself).
2. Replace your game executable with `otter.exe` (rename the original to something else).
3. Create `otter.txt` next to this executable (example below).
4. Run the game through Steam and enjoy.

## Example
Here's an example of the `otter.txt` file for Multi Theft Auto:
```
Singleplayer|gta_sa.exe
Multi Theft Auto|MTA San Andreas/Multi Theft Auto.exe
```