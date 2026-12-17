#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

The frames interpolate the demo experiment from the baseline city
(no lanes, no charge) to the demo scenario (45 km bus lanes, 60 km bike
lanes, charge 8), mirroring the real model output.
"""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#5aa9ff"
GREEN = (52, 211, 153)
AMBER = (245, 158, 11)


def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else \
        "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    if os.path.exists(p):
        return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def hx(c):
    return tuple(int(c[i:i + 2], 16) for i in (1, 3, 5))


def lerp(a, b, t):
    return a + (b - a) * t


def slider(d, x, y, w, label, frac, value, color):
    d.text((x, y), label, font=font(21, True), fill=(207, 226, 247))
    d.text((x + w - 110, y - 4), value, font=font(26, True), fill=color)
    ty = y + 44
    d.rounded_rectangle([x, ty, x + w, ty + 14], 7, fill=(255, 255, 255, 36))
    d.rounded_rectangle([x, ty, x + w * frac, ty + 14], 7, fill=color + (255,))
    kx = x + w * frac
    d.ellipse([kx - 17, ty - 10, kx + 17, ty + 24], fill=(234, 243, 255),
              outline=color, width=6)


def frame(t=1.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (6, 13, 24))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(6 + int(8 * y / H), 13 + int(16 * y / H),
                                      24 + int(28 * y / H)))
    d.ellipse([-200, -240, 440, 300], fill=hx(ACCENT) + (52,))
    d.ellipse([840, 440, 1380, 920], fill=(37, 99, 235, 44))
    # top bar pills
    d.rounded_rectangle([48, 36, 620, 92], 28, fill=(255, 255, 255, 18),
                        outline=(255, 255, 255, 45))
    d.text((72, 50), "ARA 1064 · Urban Mobility Lab", font=font(26, True),
           fill=(234, 243, 255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28,
                            fill=hx(ACCENT) if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True),
               fill=(6, 18, 31) if i == 0 else (207, 226, 247))
    d.text((52, 116), "Drag the sliders, watch the city react",
           font=font(30, True), fill=(240, 248, 255))
    # hero panel: the three sliders
    d.rounded_rectangle([48, 176, 640, 690], 32, fill=(255, 255, 255, 16),
                        outline=(255, 255, 255, 50), width=2)
    bus_km, bike_km, charge = 45 * t, 60 * t, 8 * t
    slider(d, 92, 224, 500, "BUS LANES", bus_km / 100, f"{bus_km:.0f} km", hx(ACCENT))
    slider(d, 92, 356, 500, "BIKE LANES", bike_km / 100, f"{bike_km:.0f} km", GREEN)
    slider(d, 92, 488, 500, "CONGESTION CHARGE", charge / 30, f"{charge:.1f}", AMBER)
    d.text((92, 612), "120,000 trips/day · 7.5 km avg trip",
           font=font(20), fill=(157, 185, 217))
    # KPI cards (baseline -> demo values from the real model)
    cards = [("AVG TRIP", f"{lerp(27.3, 24.3, t):.1f} min"),
             ("EMISSIONS", f"{lerp(91260, 54702, t):,.0f} kg CO2/day"),
             ("FLUIDITY", f"{lerp(45.4, 71.7, t):.1f} / 100")]
    for i, (lab, val) in enumerate(cards):
        y = 176 + i * 128
        d.rounded_rectangle([676, y, 1152, y + 108], 28, fill=(255, 255, 255, 18),
                            outline=(255, 255, 255, 45))
        d.text((706, y + 16), lab, font=font(19, True), fill=hx(ACCENT))
        d.text((706, y + 44), val, font=font(36, True), fill=(255, 255, 255))
    # modal share stacked bar
    bus, bike, car = lerp(30, 47.7, t), lerp(8, 20.7, t), lerp(62, 31.6, t)
    d.text((676, 576), "MODAL SHARE", font=font(19, True), fill=hx(ACCENT))
    x, y, w = 676, 606, 476
    for share, color, lab in [(bus, hx(ACCENT), "BUS"), (bike, GREEN, "BIKE"),
                              (car, AMBER, "CAR")]:
        sw = w * share / 100
        d.rectangle([x, y, x + sw, y + 48], fill=color + (255,))
        if sw > 92:
            d.text((x + 12, y + 12), f"{lab} {share:.1f}%", font=font(17, True),
                   fill=(6, 18, 31))
        x += sw
    d.rounded_rectangle([676, 606, 1152, 654], 14, outline=(255, 255, 255, 70), width=2)
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(1.0).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
