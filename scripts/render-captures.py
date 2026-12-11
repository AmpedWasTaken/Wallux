"""Rasterize actual Wallux ANSI demo frames into README screenshots."""
import pathlib
import sys

import pyte
from PIL import Image, ImageDraw, ImageFont

COLS, ROWS = 132, 38
FONT_PATH = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
BOLD_PATH = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf"
FONT = ImageFont.truetype(FONT_PATH, 16)
BOLD = ImageFont.truetype(BOLD_PATH, 16)
CELL_W = round(FONT.getlength("M"))
CELL_H = 20
PADDING = 16
COLORS = {
    "black": "#0a0a0a", "white": "#ededed", "red": "#ee0000",
    "green": "#00c853", "blue": "#0070f3", "yellow": "#f5a623",
    "magenta": "#bd93f9", "cyan": "#8be9fd",
    "brown": "#b58900", "gray": "#888888",
    "brightblack": "#555555", "brightwhite": "#ffffff",
    "brightred": "#ff5555", "brightgreen": "#50fa7b",
    "brightblue": "#83b9ff", "brightyellow": "#f1fa8c",
    "brightmagenta": "#ff79c6", "brightcyan": "#8be9fd",
}

def color(value, default):
    if value == "default":
        return default
    if value in COLORS:
        return COLORS[value]
    if len(value) == 6 and all(c in "0123456789abcdefABCDEF" for c in value):
        return "#" + value
    return default

def capture(source, destination):
    screen = pyte.Screen(COLS, ROWS)
    stream = pyte.Stream(screen)
    stream.feed(source.read_text(encoding="utf-8").replace("\n", "\r\n"))
    if "WALLUX" not in screen.display[0]:
        raise RuntimeError(f"Missing Wallux header in {source}")
    image = Image.new("RGB", (COLS * CELL_W + PADDING * 2,
                              ROWS * CELL_H + PADDING * 2), "#0a0a0a")
    draw = ImageDraw.Draw(image)
    for y in range(ROWS):
        for x in range(COLS):
            char = screen.buffer[y][x]
            fg = color(char.fg, "#ededed")
            bg = color(char.bg, "#0a0a0a")
            if char.reverse:
                fg, bg = bg, fg
            px, py = PADDING + x * CELL_W, PADDING + y * CELL_H
            draw.rectangle((px, py, px + CELL_W - 1, py + CELL_H - 1), fill=bg)
            if char.data.strip():
                draw.text((px, py + 1), char.data, font=BOLD if char.bold else FONT, fill=fg)
            if char.underscore:
                draw.line((px, py + CELL_H - 2, px + CELL_W - 1, py + CELL_H - 2), fill=fg)
    image.save(destination, optimize=True)

if __name__ == "__main__":
    source, destination = map(pathlib.Path, sys.argv[1:3])
    destination.mkdir(parents=True, exist_ok=True)
    for name in ("overview", "rules", "traffic", "builder"):
        capture(source / (name + ".ansi"), destination / (name + ".png"))
