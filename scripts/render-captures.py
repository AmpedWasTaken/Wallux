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
                              ROWS * CELL_H + PADDING * 2), color(screen.buffer[0][0].bg, "#0a0a0a"))
    draw = ImageDraw.Draw(image)
    # Exact terminal-cell geometry, independent of font coverage.
    dots = ((0, 0, 1), (0, 1, 2), (0, 2, 4), (0, 3, 64),
            (1, 0, 8), (1, 1, 16), (1, 2, 32), (1, 3, 128))
    strokes = {"─": "lr", "│": "ud", "┌": "rd", "┐": "ld",
               "└": "ru", "┘": "lu", "┼": "lrud", "├": "rud",
               "┤": "lud", "┬": "lrd", "┴": "lru"}
    for y in range(ROWS):
        for x in range(COLS):
            char = screen.buffer[y][x]
            fg = color(char.fg, "#ededed")
            bg = color(char.bg, "#0a0a0a")
            if char.reverse:
                fg, bg = bg, fg
            px, py = PADDING + x * CELL_W, PADDING + y * CELL_H
            draw.rectangle((px, py, px + CELL_W - 1, py + CELL_H - 1), fill=bg)
            glyph = char.data
            if len(glyph) == 1 and 0x2800 <= ord(glyph) <= 0x28ff:
                mask = ord(glyph) - 0x2800
                for dx, dy, bit in dots:
                    if mask & bit:
                        cx = px + (2 * dx + 1) * CELL_W // 4
                        cy = py + (2 * dy + 1) * CELL_H // 8
                        draw.rectangle((cx-1, cy-1, cx, cy), fill=fg)
            elif glyph in strokes:
                cx, cy = px + CELL_W // 2, py + CELL_H // 2
                endpoints = {"l": (px, cy), "r": (px+CELL_W-1, cy),
                             "u": (cx, py), "d": (cx, py+CELL_H-1)}
                for direction in strokes[glyph]:
                    draw.line(((cx, cy), endpoints[direction]), fill=fg)
            elif glyph in ("█", "▀", "▄"):
                y0 = py + (CELL_H // 2 if glyph == "▄" else 0)
                y1 = py + (CELL_H // 2 - 1 if glyph == "▀" else CELL_H - 1)
                draw.rectangle((px, y0, px+CELL_W-1, y1), fill=fg)
            elif glyph.strip():
                draw.text((px, py + 1), glyph, font=BOLD if char.bold else FONT, fill=fg)
            if char.underscore:
                draw.line((px, py + CELL_H - 2, px + CELL_W - 1, py + CELL_H - 2), fill=fg)
    image.save(destination, optimize=True)

if __name__ == "__main__":
    source, destination = map(pathlib.Path, sys.argv[1:3])
    destination.mkdir(parents=True, exist_ok=True)
    for name in ("overview", "rules", "traffic", "builder", "light", "dropdown", "palette", "focus", "shortcuts"):
        capture(source / (name + ".ansi"), destination / (name + ".png"))
