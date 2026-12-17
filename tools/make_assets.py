#!/usr/bin/env python3
"""Generate assets/print.png and assets/demo.gif with PIL (deterministic)."""
import os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
BG = "#04101e"; ACCENT = "#38bdf8"; ACCENT2 = "#818cf8"; TEXT = "#eaf6ff"; MUTED = "#a9c8e8"
TITLE = "ARA 1372 — Indigenous Languages Archive"
SLOGAN = 'A sound-archive cabinet that guards consent as carefully as files.'
METRICS = [('5', 'Records'), ('63', 'Mean score'), ('120', 'Total minutes'), ('3', 'At risk (<60)')]
VARIANT = "cabinet"
def font(size, bold=False):
    for p in ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",):
        if os.path.exists(p): return ImageFont.truetype(p, size)
    return ImageFont.load_default()
def hexrgb(h): return tuple(int(h[i:i+2], 16) for i in (1, 3, 5))
def lerp(c1, c2, t): return tuple(int(x + (y - x) * t) for x, y in zip(c1, c2))
def frame(step=0, w=1200, h=760):
    img = Image.new("RGB", (w, h), hexrgb(BG)); d = ImageDraw.Draw(img, "RGBA")
    for i in range(h):
        d.line([(0, i), (w, i)], fill=lerp(hexrgb(BG), hexrgb(ACCENT), 0.16 * (1 - i / h)) + (255,))
    d.rounded_rectangle([48, 40, w-48, h-40], 34, fill=(255,255,255,18), outline=(255,255,255,60), width=2)
    d.rounded_rectangle([80, 72, 330, 118], 23, fill=(255,255,255,26))
    d.text((104, 84), "ARA 1372 · 13720", font=font(24, True), fill=TEXT)
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = w - 330 + i * 86
        d.rounded_rectangle([x, 72, x+74, 118], 23, fill=hexrgb(ACCENT)+(255,) if i == step % 3 else (255,255,255,26))
        d.text((x+22, 84), lab, font=font(24, True), fill="#140b03" if i == step % 3 else TEXT)
    size = 52
    while size > 24 and d.textlength(TITLE, font=font(size, True)) > w - 160: size -= 2
    d.text((80, 150), TITLE, font=font(size, True), fill=TEXT)
    ssize = 26
    while ssize > 15 and d.textlength(SLOGAN, font=font(ssize, True)) > w - 160: ssize -= 1
    d.text((80, 222), SLOGAN, font=font(ssize, True), fill=ACCENT)
    d.rounded_rectangle([80, 272, 760, 310], 19, outline=hexrgb(ACCENT)+(255,), width=2)
    d.text((100, 281), "Fictional demo data — labelled", font=font(20, True), fill=ACCENT)
    # hero motif per variant
    if VARIANT == "trail":
        pts = [(110+ i*28, 430 - int(70*__import__("math").sin(i/3.2))) for i in range(36)]
        d.line(pts, fill=hexrgb(ACCENT)+(255,), width=7)
        for i in (4, 14, 24, 33):
            x, y = pts[i]; d.ellipse([x-17, y-17, x+17, y+17], fill=hexrgb(ACCENT2)+(255,))
    elif VARIANT == "cabinet":
        hs = [70,140,95,180,110,55,155,90,190,75,135,60,165,85,120,65,150,100,80,145,105,70,130,90,170]
        for i, hh in enumerate(hs):
            x = 100 + i*40; d.rounded_rectangle([x, 430-hh//2, x+22, 430+hh//2], 11, fill=hexrgb(ACCENT if i%3 else ACCENT2)+(255,))
    elif VARIANT == "network":
        nodes = [(180,430),(400,345),(620,420),(860,340),(500,520),(880,515)]
        for i,j in [(0,1),(1,2),(2,3),(1,4),(4,2),(0,4),(4,5),(2,5),(3,5)]:
            d.line([nodes[i], nodes[j]], fill=hexrgb(ACCENT)+(220,), width=5)
        for i,(x,y) in enumerate(nodes):
            r = 34 if i == step % len(nodes) else 26
            d.ellipse([x-r,y-r,x+r,y+r], fill=hexrgb(ACCENT if i%2 else ACCENT2)+(255,))
            d.text((x-9,y-14), chr(65+i), font=font(28, True), fill="#021714")
    else:
        d.rounded_rectangle([90, 470, 1110, 505], 17, fill=hexrgb(ACCENT)+(255,))
        for i,(x,c) in enumerate([(150,ACCENT2),(420,ACCENT),(690,"#fda4af")]):
            d.rounded_rectangle([x, 380-(12 if i==step%3 else 0), x+210, 472-(12 if i==step%3 else 0)], 20, fill=hexrgb(c)+(255,))
        d.ellipse([960,365,1050,455], fill=hexrgb(ACCENT)+(255,)); d.ellipse([985,390,1025,430], fill=hexrgb(BG)+(255,))
    cw = (w - 160 - 36) // 4
    for i, (val, lab) in enumerate(METRICS):
        x = 80 + i * (cw + 12)
        d.rounded_rectangle([x, 565, x+cw, 685], 24, fill=(255,255,255,22), outline=(255,255,255,55), width=2)
        d.text((x+22, 585), str(val), font=font(46, True), fill=ACCENT if i%2==0 else ACCENT2)
        d.text((x+22, 645), lab[:24], font=font(20, True), fill=MUTED)
    return img
def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i) for i in range(6)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True, append_images=frames[1:], duration=420, loop=0)
    print("wrote assets/print.png and assets/demo.gif")
if __name__ == "__main__": main()
