# 生成公众号封面：茶园区块链背景 + 论文标题精准排版
# 运行：python scripts/make_cover.py
from PIL import Image, ImageDraw, ImageFont, ImageFilter
import os

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
BG = os.path.join(ROOT, "封面背景.png")
OUT = os.path.join(ROOT, "公众号封面.png")
OUT_SMALL = os.path.join(ROOT, "公众号封面_900x383.png")
FONT_TITLE = r"C:\Windows\Fonts\Source Han Serif SC Heavy (TrueType).ttf"
FONT_KICKER = r"C:\Windows\Fonts\Noto Sans SC Medium (TrueType).otf"

W, H = 1800, 766
im = Image.open(BG).convert("RGB")
# 裁为 2.35:1 并缩放到 1800x766
target_ratio = W / H
w, h = im.size
if w / h > target_ratio:
    nw = int(h * target_ratio)
    im = im.crop(((w - nw) // 2, 0, (w + nw) // 2, h))
else:
    nh = int(w / target_ratio)
    im = im.crop((0, (h - nh) // 2, w, (h + nh) // 2))
im = im.resize((W, H), Image.Resampling.LANCZOS)

# 左侧暗色渐变蒙版，保证白色标题清晰
overlay = Image.new("RGBA", (W, H), (0, 0, 0, 0))
od = ImageDraw.Draw(overlay)
for x in range(W):
    # 左侧透明度 0.78，向右平滑过渡到 0
    t = min(1.0, max(0.0, (x - 120) / 1180))
    a = int(200 * (1 - t) ** 1.4)
    od.line([(x, 0), (x, H)], fill=(7, 32, 23, a))
# 底部轻微压暗
for y in range(int(H * 0.72), H):
    a = int(60 * (y - H * 0.72) / (H * 0.28))
    od.line([(0, y), (W, y)], fill=(7, 28, 20, a))
im = Image.alpha_composite(im.convert("RGBA"), overlay)
draw = ImageDraw.Draw(im)

font_title = ImageFont.truetype(FONT_TITLE, 74)
font_kicker = ImageFont.truetype(FONT_KICKER, 26)
font_sub = ImageFont.truetype(FONT_KICKER, 24)

x = 112
# 顶栏：毕业论文 + 金色短线
kicker = "毕业论文  ·  区块链茶叶溯源"
draw.text((x, 152), kicker, font=font_kicker, fill=(232, 205, 142))
draw.rounded_rectangle((x, 202, x + 82, 207), radius=2, fill=(232, 205, 142))

lines = [
    "基于区块链的信阳毛尖",
    "茶叶全生命周期溯源系统",
    "的设计与实现",
]
y = 238
for line in lines:
    # 轻微阴影提升对比度
    draw.text((x + 2, y + 3), line, font=font_title, fill=(4, 20, 14, 150))
    draw.text((x, y), line, font=font_title, fill=(255, 255, 255, 255))
    y += 108

# 底部小字，呼应推文主题
draw.text((x, 620), "从手搓皮毛到一小时复现 · 完整代码已开源", font=font_sub, fill=(214, 232, 220, 235))

final = im.convert("RGB")
final.save(OUT, quality=95)
final.resize((900, 383), Image.Resampling.LANCZOS).save(OUT_SMALL, quality=95)
print("已生成:", OUT, final.size)
print("已生成:", OUT_SMALL, (900, 383))
