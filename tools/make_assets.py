#!/usr/bin/env python3
"""Generate print.png + demo.gif (PIL). Deterministic, offline."""
import math, os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
ACCENT = "#fbbf24"; TITLE = "AI Music Futures Notebook"; N = "2092"; MOTIF = "waves"
def font(sz, bold=False):
    for p in ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]:
        if os.path.exists(p): return ImageFont.truetype(p, sz)
    return ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2], 16) for i in (1, 3, 5))
def frame(phase):
    img = Image.new("RGB", (1280, 720), (12, 12, 20)); d = ImageDraw.Draw(img, "RGBA")
    ac = hx(ACCENT)
    for i in range(720):
        d.line([(0, i), (1280, i)], fill=(12 + i // 28, 12 + i // 40, 20 + i // 22))
    d.rounded_rectangle([60, 50, 350, 96], 23, outline=ac + (255,), width=2)
    d.text((84, 62), "ARA " + N + " · LOCAL", font=font(22, True), fill=ac)
    d.text((60, 130), TITLE, font=font(52, True), fill=(245, 245, 250))
    d.text((62, 200), "Compose with AI, keep the rights clear.", font=font(26), fill=(190, 190, 200))
    d.rounded_rectangle([60, 270, 1220, 560], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 45))
    if MOTIF == "waves":
        for r in range(5):
            y = 330 + r * 42; d.line([(100, y), (1180, y)], fill=(255, 255, 255, 60))
            for x in range(110, 1170, 14):
                h = 12 + 34 * abs(math.sin(x / 90 + phase + r))
                d.line([(x, y - h / 2), (x, y + h / 2)], fill=ac + (230,), width=5)
    elif MOTIF == "arena":
        d.ellipse([440, 300, 840, 540], outline=ac + (255,), width=5)
        d.ellipse([590, 380, 690, 460], outline=(255, 255, 255, 120), width=3)
        for k in range(6):
            ang = phase + k * math.pi / 3; x = 640 + 200 * math.cos(ang); y = 420 + 110 * math.sin(ang)
            d.rounded_rectangle([x - 34, y - 24, x + 34, y + 24], 10, fill=ac + (220,))
            d.ellipse([x - 8, y - 8, x + 8, y + 8], fill=(20, 20, 28, 255))
    else:
        d.polygon([(520, 300), (600, 285), (680, 285), (760, 300), (830, 370), (760, 400), (760, 545), (520, 545), (520, 400), (450, 370)], outline=ac + (255,), width=5)
        for k in range(5):
            y = 340 + k * 42; pts = [(540 + 22 * j, y + 10 * math.sin(j + phase + k)) for j in range(10)]
            d.line(pts, fill=ac + (200,), width=3)
            d.ellipse([pts[-1][0] - 6, pts[-1][1] - 6, pts[-1][0] + 6, pts[-1][1] + 6], fill=ac + (255,))
    for k, (lab, val) in enumerate([('DEMO SCORE', '69.0'), ('TRACKS', '4'), ('RIGHTS FLAGS', 'live')]):
        x = 60 + k * 400
        d.rounded_rectangle([x, 590, x + 360, 680], 20, fill=(255, 255, 255, 16), outline=(255, 255, 255, 40))
        d.text((x + 24, 606), lab, font=font(20), fill=(170, 170, 180))
        d.text((x + 24, 632), val, font=font(34, True), fill=ac)
    return img
os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
frame(0.6).save(os.path.join(ROOT, "assets", "print.png"))
frames = [frame(i * 0.55) for i in range(12)]
frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True, append_images=frames[1:], duration=140, loop=0)
print("assets ok")
