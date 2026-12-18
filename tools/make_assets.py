#!/usr/bin/env python3
"""Generate assets/print.png and assets/demo.gif (PIL only, offline, deterministic)."""
import math, os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#60a5fa"; ACCENT2 = "#2563eb"; TITLE = "ARA 1412 · Mission Timeline"; SUB = "1957 → 2024 · seven agencies, one ribbon"
HERO = "ribbon"; LABELS = [('1957', 'Sputnik 1'), ('1961', 'Vostok 1'), ('1969', 'Apollo 11'), ('1977', 'Voyager 1'), ('1990', 'Hubble'), ('1998', 'ISS'), ('2018', 'Parker'), ('2024', 'Europa Clip.')]; BIG = [('28', 'MISSIONS'), ('7', 'AGENCIES'), ('6', 'CREWED'), ('67', 'YEARS')]

def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans%s.ttf" % ("-Bold" if bold else "")
    return ImageFont.truetype(p, size) if os.path.exists(p) else ImageFont.load_default()

def hx(c): return tuple(int(c[i:i+2], 16) for i in (1, 3, 5))

def orb(d, cx, cy, r, hue_shift):
    base = hx(ACCENT)
    for i in range(r, 0, -3):
        f = i / r
        col = tuple(min(255, int(base[j] * (0.25 + 0.75 * (1 - f)) + (40 if j == 2 else 0) * f)) for j in range(3))
        d.ellipse([cx - i + hue_shift * (r - i) // 6, cy - i, cx + i + hue_shift * (r - i) // 6, cy + i], fill=col + (255,))
    d.ellipse([cx - r // 2, cy - r // 2, cx - r // 6, cy - r // 6], fill=(255, 255, 255, 90))

def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (7, 10, 24)); d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(7 + int(10 * y / H), 10 + int(8 * y / H), 24 + int(22 * y / H)))
    for i in range(90):  # deterministic stars
        x = (i * 137) % W; y = (i * 89) % H; s = 1 + (i % 3)
        d.ellipse([x, y, x + s, y + s], fill=(255, 255, 255, 70 + (i * 37) % 140))
    d.ellipse([-200, -260, 460, 300], fill=hx(ACCENT) + (52,))
    d.ellipse([840, 430, 1380, 920], fill=hx(ACCENT2) + (44,))
    d.rounded_rectangle([48, 34, 620, 92], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 48))
    d.text((74, 49), TITLE, font=font(26, True), fill=(238, 244, 255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 34, x + 60, 92], 28, fill=hx(ACCENT) if i == 0 else (255, 255, 255, 20))
        d.text((x + 15, 50), lab, font=font(20, True), fill=(8, 12, 28) if i == 0 else (225, 232, 250))
    d.text((52, 112), SUB, font=font(31, True), fill=(242, 246, 255))
    # KPI strip
    for i, (num, lab) in enumerate(BIG):
        x = 48 + i * 282
        d.rounded_rectangle([x, 162, x + 262, 252], 24, fill=(255, 255, 255, 15), outline=(255, 255, 255, 42))
        d.text((x + 22, 176), num, font=font(42, True), fill=hx(ACCENT))
        d.text((x + 22, 224), lab, font=font(17), fill=(185, 198, 225))
    # hero panel
    d.rounded_rectangle([48, 276, 1152, 706], 32, fill=(255, 255, 255, 13), outline=(255, 255, 255, 46), width=2)
    if HERO == "ribbon":
        y0 = 492
        for i in range(8):  # decade bands
            x = 92 + i * 126
            if i % 2 == 0:
                d.rounded_rectangle([x, 306, x + 126, 678], 18, fill=(255, 255, 255, 9))
            d.text((x + 8, 646), str(1950 + i * 10) + "s", font=font(17, True), fill=(150, 170, 205))
        pts = [(92 + i * 8, y0 + 26 * math.sin(i / 9.0)) for i in range(127)]
        d.line(pts, fill=hx(ACCENT), width=7)
        d.line([(92, y0), (1108, y0)], fill=(255, 255, 255, 60), width=2)
        active = int(t * (len(LABELS) - 1))
        for i, (yr, name) in enumerate(LABELS):
            x = 120 + i * (940 // max(1, len(LABELS) - 1))
            up = i % 2 == 0
            ny = y0 + int(26 * math.sin((x - 92) / 72.0))
            ly = ny - 118 if up else ny + 58
            d.line([(x, ny), (x, ly + (44 if up else 0))], fill=hx(ACCENT) + (170,), width=3)
            r = 15 if i == active else 10
            d.ellipse([x - r, ny - r, x + r, ny + r], fill=hx(ACCENT) if i == active else (13, 20, 42, 255),
                      outline=(255, 255, 255, 255), width=3)
            d.rounded_rectangle([x - 62, ly, x + 62, ly + 46], 14,
                                fill=hx(ACCENT) + (235,) if i == active else (255, 255, 255, 22))
            d.text((x - 52, ly + 5), yr, font=font(17, True), fill=(8, 12, 28) if i == active else hx(ACCENT))
            d.text((x - 52, ly + 25), name[:13], font=font(14), fill=(8, 12, 28) if i == active else (220, 230, 250))
    else:  # card wall
        active = int(t * (len(LABELS) - 1))
        for i, (name, meta) in enumerate(LABELS):
            col, row = i % 4, i // 4
            x, y = 76 + col * 272, 302 + row * 196
            hot = i == active
            d.rounded_rectangle([x, y, x + 248, y + 176], 26,
                                fill=hx(ACCENT) + (46,) if hot else (255, 255, 255, 15),
                                outline=hx(ACCENT) + (255,) if hot else (255, 255, 255, 44), width=3 if hot else 1)
            orb(d, x + 58, y + 62, 38, (i % 5) - 2)
            d.ellipse([x + 8, y + 46, x + 108, y + 80], outline=hx(ACCENT) + (190,), width=3)
            d.text((x + 112, y + 30), name[:14], font=font(20, True), fill=(240, 244, 255))
            d.text((x + 112, y + 58), meta, font=font(16), fill=hx(ACCENT))
            d.rounded_rectangle([x + 20, y + 122, x + 118, y + 152], 15, fill=hx(ACCENT) + (220,))
            d.text((x + 34, y + 127), "TRANSIT" if i % 2 == 0 else "RADIAL VEL.", font=font(13, True), fill=(10, 8, 28))
            d.text((x + 132, y + 126), str(1995 + i * 3), font=font(17, True), fill=(200, 212, 240))
    return img

def main():
    assets = os.path.join(ROOT, "assets"); os.makedirs(assets, exist_ok=True)
    frame(0.35).save(os.path.join(assets, "print.png"))
    frames = [frame(i / 11.0).resize((900, 562)) for i in range(12)]
    frames[0].save(os.path.join(assets, "demo.gif"), save_all=True, append_images=frames[1:],
                   duration=260, loop=0, optimize=True)
    print("wrote assets/print.png and assets/demo.gif")

if __name__ == "__main__":
    main()
