"""生成 tabBar 图标（81x81 PNG），避免依赖外部图标库。

用法：python scripts/gen-tabbar-icons.py
"""

from pathlib import Path

from PIL import Image, ImageDraw

SIZE = 81
SCALE = 4
STROKE = 5 * SCALE
COLORS = {"normal": (148, 163, 184, 255), "active": (37, 99, 235, 255)}
OUT_DIR = Path(__file__).resolve().parent.parent / "src" / "static" / "tabbar"


def canvas():
    img = Image.new("RGBA", (SIZE * SCALE, SIZE * SCALE), (0, 0, 0, 0))
    return img, ImageDraw.Draw(img)


def line(draw, points, color):
    draw.line([(x * SCALE, y * SCALE) for x, y in points], fill=color, width=STROKE, joint="curve")


def home(draw, color):
    line(draw, [(14, 38), (40, 15), (66, 38)], color)
    line(draw, [(20, 34), (20, 66), (60, 66), (60, 34)], color)
    line(draw, [(33, 66), (33, 48), (47, 48), (47, 66)], color)


def jobs(draw, color):
    draw.rounded_rectangle(
        [12 * SCALE, 28 * SCALE, 68 * SCALE, 65 * SCALE],
        radius=6 * SCALE,
        outline=color,
        width=STROKE,
    )
    line(draw, [(30, 28), (30, 19), (50, 19), (50, 28)], color)
    line(draw, [(12, 44), (68, 44)], color)
    line(draw, [(38, 44), (38, 51), (42, 51), (42, 44)], color)


def message(draw, color):
    draw.rounded_rectangle(
        [12 * SCALE, 16 * SCALE, 68 * SCALE, 56 * SCALE],
        radius=10 * SCALE,
        outline=color,
        width=STROKE,
    )
    line(draw, [(27, 56), (27, 68), (41, 56)], color)
    for x in (28, 40, 52):
        draw.ellipse(
            [(x - 2) * SCALE, 34 * SCALE, (x + 2) * SCALE, 38 * SCALE],
            fill=color,
        )


def resume(draw, color):
    line(draw, [(20, 12), (52, 12), (64, 24), (64, 68), (20, 68), (20, 12)], color)
    line(draw, [(52, 12), (52, 24), (64, 24)], color)
    for y in (38, 48, 58):
        line(draw, [(29, y), (54, y)], color)


def profile(draw, color):
    draw.ellipse([28 * SCALE, 12 * SCALE, 52 * SCALE, 36 * SCALE], outline=color, width=STROKE)
    draw.arc(
        [14 * SCALE, 42 * SCALE, 66 * SCALE, 88 * SCALE],
        start=200,
        end=340,
        fill=color,
        width=STROKE,
    )


SHAPES = {"home": home, "jobs": jobs, "message": message, "resume": resume, "profile": profile}


def main():
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    for name, shape in SHAPES.items():
        for state, color in COLORS.items():
            img, draw = canvas()
            shape(draw, color)
            img = img.resize((SIZE, SIZE), Image.LANCZOS)
            suffix = "-active" if state == "active" else ""
            img.save(OUT_DIR / f"{name}{suffix}.png")
    print(f"generated {len(SHAPES) * len(COLORS)} icons in {OUT_DIR}")


if __name__ == "__main__":
    main()
