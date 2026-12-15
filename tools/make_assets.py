#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) a partir da saída
REAL de `./bin/ara828 demo` — títulos, sementes e nº de elementos
parseados na hora. A cena é a galeria da UI: parede com spots, quatro
molduras douradas (uma por sistema), plaqueta de museu e banco central.
No GIF, o destaque passeia pelas obras e a plaqueta acompanha."""
import math
import random
import re
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 820, 460
FD = "/usr/share/fonts/truetype/dejavu/"
SERIF = lambda t: ImageFont.truetype(FD + "DejaVuSerif.ttf", t)        # noqa: E731
SERIF_B = lambda t: ImageFont.truetype(FD + "DejaVuSerif-Bold.ttf", t)  # noqa: E731
SERIF_I = lambda t: ImageFont.truetype(FD + "DejaVuSerif-Italic.ttf", t)  # noqa: E731


def ler_demo():
    saida = subprocess.run(
        [str(RAIZ / "bin" / "ara828"), "demo"],
        capture_output=True, text=True, check=True, cwd=RAIZ,
    ).stdout
    padrao = re.compile(r'\[\d\] "(.+?)" — (.+?) · semente (\d+) · paleta (.+)\n\s+(\d+) elementos')
    obras = [{"titulo": t, "sistema": s, "semente": int(sem), "paleta": p, "elementos": int(e)}
             for t, s, sem, p, e in padrao.findall(saida)]
    if len(obras) != 4:
        sys.exit(f"demo inesperada: {len(obras)} obras parseadas")
    return obras


def arte_fluxo(d, caixa, fase):
    x0, y0, x1, y1 = caixa
    d.rectangle(caixa, fill=(11, 34, 57))
    rnd = random.Random(828)
    cores = [(127, 209, 232), (63, 167, 196), (232, 246, 249), (242, 193, 78), (46, 125, 155)]
    for i in range(90):
        x, y = rnd.uniform(x0, x1), rnd.uniform(y0, y1)
        pontos = []
        for _ in range(30):
            pontos.append((x, y))
            ang = math.sin(x * 0.012 + fase) * 2.2 + math.cos(y * 0.014) * 1.4
            x += math.cos(ang) * 6
            y += math.sin(ang) * 6
        d.line(pontos, fill=cores[i % 5], width=2)


def arte_planta(d, caixa, fase):
    x0, y0, x1, y1 = caixa
    d.rectangle(caixa, fill=(22, 40, 28))
    cores = [(143, 206, 110), (63, 125, 68), (230, 242, 216), (217, 164, 65)]

    def ramo(x, y, ang, comp, prof):
        if prof == 0 or comp < 3:
            return
        nx, ny = x + math.cos(ang) * comp, y + math.sin(ang) * comp
        d.line([x, y, nx, ny], fill=cores[min(4 - prof, 3)], width=max(1, prof - 1))
        balanco = math.sin(fase + prof) * 0.03
        ramo(nx, ny, ang - 0.52 + balanco, comp * 0.74, prof - 1)
        ramo(nx, ny, ang + 0.46 + balanco, comp * 0.74, prof - 1)

    ramo((x0 + x1) / 2, y1 - 8, -math.pi / 2, (y1 - y0) * 0.30, 8)


def arte_automato(d, caixa, fase):
    x0, y0, x1, y1 = caixa
    d.rectangle(caixa, fill=(244, 236, 217))
    colunas = 76
    cel = (x1 - x0) / colunas
    linha = [False] * colunas
    linha[colunas // 2] = True
    cores = [(34, 48, 74), (140, 47, 57), (56, 97, 140), (90, 70, 50)]
    y = y0
    geracao = 0
    while y + cel <= y1:
        for i, viva in enumerate(linha):
            if viva:
                d.rectangle([x0 + i * cel, y, x0 + (i + 1) * cel, y + cel],
                            fill=cores[geracao % 4])
        linha = [((30 >> ((4 if linha[i - 1] else 0) | (2 if linha[i] else 0) |
                           (1 if linha[(i + 1) % colunas] else 0))) & 1) == 1
                 for i in range(colunas)]
        y += cel
        geracao += 1


def arte_voronoi(d, caixa, fase):
    x0, y0, x1, y1 = caixa
    rnd = random.Random(7)
    pontos = [(rnd.uniform(x0 + 14, x1 - 14), rnd.uniform(y0 + 14, y1 - 14))
              for _ in range(26)]
    cores = [(255, 158, 94), (228, 87, 46), (242, 209, 107), (201, 79, 124), (255, 232, 214)]
    passo = 6
    for gy in range(int(y0), int(y1), passo):
        for gx in range(int(x0), int(x1), passo):
            dono = min(range(26), key=lambda i: (gx - pontos[i][0]) ** 2 + (gy - pontos[i][1]) ** 2)
            d.rectangle([gx, gy, gx + passo, gy + passo], fill=cores[dono % 5])
    for px, py in pontos:
        d.ellipse([px - 2.5, py - 2.5, px + 2.5, py + 2.5], fill=(43, 21, 48))


ARTES = [arte_fluxo, arte_planta, arte_automato, arte_voronoi]


def cena(obras, destaque, fase):
    img = Image.new("RGB", (L, A), (36, 26, 16))
    d = ImageDraw.Draw(img, "RGBA")
    # parede
    d.rectangle([18, 10, 802, 372], fill=(233, 224, 200))
    for cx in (150, 410, 670):
        d.polygon([(cx - 16, 10), (cx + 16, 10), (cx + 150, 372), (cx - 150, 372)],
                  fill=(255, 240, 195, 42))
    d.text((410, 22), "ARA 828 · Arte Generativa", font=SERIF_B(25),
           fill=(58, 44, 28), anchor="ma")
    # quatro molduras
    for i, obra in enumerate(obras):
        x0 = 44 + i * 192
        caixa = (x0, 74, x0 + 168, 288)
        if i == destaque:
            d.rectangle([x0 - 9, 65, x0 + 177, 297], outline=(242, 193, 78), width=5)
        d.rectangle([x0 - 6, 68, x0 + 174, 294], fill=(138, 106, 47))
        d.rectangle([x0 - 2, 72, x0 + 170, 290], fill=(247, 242, 228))
        camada = Image.new("RGB", (L, A), (0, 0, 0))
        ARTES[i](ImageDraw.Draw(camada), caixa, fase)
        mascara = Image.new("L", (L, A), 0)
        ImageDraw.Draw(mascara).rectangle(caixa, fill=255)
        img.paste(camada, (0, 0), mascara)
        d = ImageDraw.Draw(img, "RGBA")
        d.text(((caixa[0] + caixa[2]) / 2, 302), obra["titulo"], font=SERIF_I(13),
               fill=(58, 44, 28), anchor="ma")
    # plaqueta da obra em destaque
    o = obras[destaque]
    d.rectangle([292, 324, 528, 366], fill=(251, 248, 239), outline=(184, 168, 136))
    d.text((410, 330), f'“{o["titulo"]}” — {o["sistema"].lower()}', font=SERIF_I(13),
           fill=(58, 44, 28), anchor="ma")
    d.text((410, 348), f'semente {o["semente"]} · paleta {o["paleta"]} · {o["elementos"]} elementos',
           font=SERIF(12), fill=(122, 100, 64), anchor="ma")
    # piso e banco central
    d.rectangle([18, 372, 802, 450], fill=(154, 107, 56))
    for i in range(9):
        x = 18 + i * 98
        d.line([x, 372, x - 26, 450], fill=(133, 90, 44), width=3)
    d.rounded_rectangle([300, 398, 520, 412], 3, fill=(201, 143, 78), outline=(138, 90, 43))
    d.rectangle([326, 412, 338, 442], fill=(76, 53, 32))
    d.rectangle([482, 412, 494, 442], fill=(76, 53, 32))
    return img


def main():
    obras = ler_demo()
    (RAIZ / "assets").mkdir(exist_ok=True)
    cena(obras, 0, 0.6).save(RAIZ / "assets" / "print.png")
    quadros = [cena(obras, (i // 3) % 4, i * 0.45) for i in range(12)]
    quadros[0].save(RAIZ / "assets" / "demo.gif", save_all=True,
                    append_images=quadros[1:], duration=300, loop=0)
    print("assets gerados: print.png e demo.gif (12 quadros, 820x460)")


if __name__ == "__main__":
    main()
