#!/usr/bin/env python3
"""Assets do ARA 460 Muralha (820x460): print.png, demo.gif, logo.svg.

Desenha a muralha medieval da interface — torres de pedra com ameias,
estandartes com as notas da demo (20/100/78), tochas, portão com grade
e escudo da média 66,0 — só com PIL, sem rede.
"""
import math
import os
import random

from PIL import Image, ImageDraw, ImageFont

W, H = 820, 460
RAIZ = os.path.join(os.path.dirname(__file__), "..")
ASSETS = os.path.join(RAIZ, "assets")

CEU_TOPO = (35, 42, 66)
CEU_BASE = (107, 74, 63)
PEDRA = (141, 133, 119)
PEDRA_ESCURA = (93, 86, 74)
JUNTA = (111, 103, 91)
PERGAMINHO = (243, 231, 200)
TINTA = (46, 36, 24)
VERMELHO = (160, 58, 40)
VERDE = (62, 125, 78)
AMBAR = (201, 138, 45)
AZUL_ESCUDO = (49, 66, 126)


def fonte(tamanho, negrito=False, italico=False):
    nomes = []
    if negrito:
        nomes.append("DejaVuSerif-Bold.ttf")
    elif italico:
        nomes.append("DejaVuSerif-Italic.ttf")
    else:
        nomes.append("DejaVuSerif.ttf")
    for nome in nomes:
        for pasta in ("/usr/share/fonts/truetype/dejavu", "/usr/share/fonts"):
            caminho = os.path.join(pasta, nome)
            if os.path.exists(caminho):
                return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def pedra(d, x0, y0, x1, y1, rng):
    d.rectangle([x0, y0, x1, y1], fill=PEDRA, outline=PEDRA_ESCURA, width=3)
    y = y0 + 24
    linha = 0
    while y < y1 - 4:
        d.line([x0, y, x1, y], fill=JUNTA, width=2)
        desloc = 30 if linha % 2 else 0
        x = x0 + desloc + 58
        while x < x1 - 4:
            d.line([x, y - 24, x, y], fill=JUNTA, width=2)
            x += 58
        y += 24
        linha += 1
    # Manchas de idade, determinísticas.
    for _ in range((x1 - x0) * (y1 - y0) // 9000):
        cx, cy = rng.randint(x0 + 6, x1 - 6), rng.randint(y0 + 6, y1 - 6)
        d.ellipse([cx - 5, cy - 3, cx + 5, cy + 3], fill=(128, 119, 104))


def ameias(d, x0, x1, y_topo):
    x = x0
    while x + 26 <= x1:
        d.rectangle([x, y_topo - 24, x + 26, y_topo], fill=PEDRA,
                    outline=PEDRA_ESCURA, width=2)
        x += 44


def torre(d, x0, x1, y_topo, y_base, rng):
    pedra(d, x0, y_topo, x1, y_base, rng)
    ameias(d, x0, x1, y_topo)
    cx = (x0 + x1) // 2
    # Janela acesa em arco.
    d.rounded_rectangle([cx - 12, y_topo + 34, cx + 12, y_topo + 82],
                        radius=12, fill=(242, 193, 78), outline=(74, 66, 54), width=3)
    d.line([cx, y_topo + 36, cx, y_topo + 80], fill=(138, 77, 8), width=3)


def estandarte(d, cx, y_topo, altura, cor, nota, nome):
    largura = 92
    x0, x1 = cx - largura // 2, cx + largura // 2
    d.rectangle([x0 - 4, y_topo - 6, x1 + 4, y_topo], fill=(58, 49, 40))
    if altura < 12:
        return
    y1 = y_topo + altura
    d.polygon([(x0, y_topo), (x1, y_topo), (x1, y1), (cx, y1 - 16), (x0, y1)],
              fill=cor, outline=(58, 49, 40))
    if altura > 52:
        d.text((cx, y_topo + 26), str(nota), font=fonte(30, negrito=True),
               fill=(247, 239, 219), anchor="mm")
    if altura > 84:
        d.text((cx, y_topo + 56), nome, font=fonte(11),
               fill=(247, 239, 219), anchor="mm")


def tocha(d, cx, cy, fase):
    d.rectangle([cx - 4, cy, cx + 4, cy + 42], fill=(84, 57, 31),
                outline=(58, 40, 18), width=2)
    tremor = math.sin(fase * 2.4 + cx) * 2
    d.ellipse([cx - 11, cy - 34, cx + 11, cy + 2], fill=(199, 81, 15))
    d.ellipse([cx - 7 + tremor, cy - 28, cx + 7 + tremor, cy],
              fill=(242, 167, 27))
    d.ellipse([cx - 3 + tremor, cy - 18, cx + 3 + tremor, cy - 2],
              fill=(255, 243, 176))


def cena(progresso=1.0, fase=0, media=66.0, pergaminho=True):
    """progresso 0..1 desenrola os estandartes; media conta no escudo."""
    img = Image.new("RGB", (W, H), CEU_TOPO)
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        t = y / H
        cor = tuple(int(CEU_TOPO[i] + (CEU_BASE[i] - CEU_TOPO[i]) * t)
                    for i in range(3))
        d.line([0, y, W, y], fill=cor)
    rng = random.Random(460)
    for _ in range(70):
        x, y = rng.randint(0, W), rng.randint(0, 190)
        d.ellipse([x, y, x + 2, y + 2], fill=(232, 220, 192, 180))
    # Lua crescente.
    d.ellipse([688, 26, 744, 82], fill=(232, 220, 192))
    d.ellipse([676, 18, 728, 74], fill=(44, 51, 80))
    base = 404
    # Muro central e torres.
    pedra(d, 118, 150, 512, base, rng)
    ameias(d, 118, 512, 150)
    torre(d, 8, 126, 92, base, rng)
    torre(d, 504, 622, 92, base, rng)
    # Estandartes das três fontes da demo.
    altura = int(88 * min(1.0, progresso * 1.25))
    estandarte(d, 196, 162, altura, VERMELHO, 20, "resposta-salva")
    estandarte(d, 315, 162, altura, VERDE, 100, "nginx.conf")
    estandarte(d, 434, 162, altura, AMBAR, 78, "cors.json")
    # Portão de madeira com grade.
    gx0, gx1, gy = 240, 390, 268
    d.pieslice([gx0, gy - 62, gx1, gy + 62], 180, 360, fill=(93, 63, 34),
               outline=(74, 66, 54), width=4)
    d.rectangle([gx0, gy, gx1, base], fill=(93, 63, 34),
                outline=(74, 66, 54), width=4)
    for x in range(gx0 + 24, gx1, 25):
        d.line([x, gy - 40, x, base], fill=(76, 51, 25), width=3)
    for x in range(gx0 + 14, gx1, 18):
        d.line([x, gy - 46, x, base], fill=(28, 28, 32), width=4)
    for y in range(gy - 20, base, 34):
        d.line([gx0 + 2, y, gx1 - 2, y], fill=(28, 28, 32), width=4)
    # Escudo da média sobre o portão.
    cx, cy = 315, 274
    d.polygon([(cx - 52, cy - 40), (cx + 52, cy - 40), (cx + 52, cy + 14),
               (cx, cy + 48), (cx - 52, cy + 14)], fill=AZUL_ESCUDO,
              outline=(201, 162, 39), width=3)
    texto_media = f"{media:.1f}".replace(".", ",")
    d.text((cx, cy - 14), texto_media, font=fonte(30, negrito=True),
           fill=(247, 239, 219), anchor="mm")
    d.text((cx, cy + 12), "Vigiada", font=fonte(13, italico=True),
           fill=(247, 239, 219), anchor="mm")
    tocha(d, 196, 300, fase)
    tocha(d, 434, 300, fase + 2)
    # Chão e caminho de terra.
    d.rectangle([0, base, W, H], fill=(35, 45, 24))
    d.line([0, base, W, base], fill=(85, 102, 60), width=4)
    d.polygon([(288, base), (342, base), (392, H), (238, H)],
              fill=(119, 102, 76))
    # Placa de madeira com o título.
    d.rounded_rectangle([18, 14, 430, 66], radius=6, fill=(84, 57, 31),
                        outline=(58, 40, 18), width=3)
    d.text((34, 40), "ARA 460 · MURALHA", font=fonte(26, negrito=True),
           fill=(240, 230, 207), anchor="lm")
    if pergaminho:
        x0, y0, x1, y1 = 636, 104, 804, 404
        d.rounded_rectangle([x0, y0, x1, y1], radius=4, fill=PERGAMINHO,
                            outline=(201, 176, 120), width=2)
        linhas = [
            ("Registro da vigia", 16, True, TINTA),
            ("16 achados · 1 crítico", 12, False, (140, 29, 13)),
            ("", 8, False, TINTA),
            ("x crítica -18", 12, True, (140, 29, 13)),
            ("  curinga * + credenciais", 11, False, TINTA),
            ("x alta -12  CORS *", 12, False, TINTA),
            ("x alta -8  sem CSP", 12, False, TINTA),
            ("x média -8  sem HSTS", 12, False, TINTA),
            ("x média -6  clickjacking", 12, False, TINTA),
            ("", 8, False, TINTA),
            ("+ nginx.conf 100/100", 12, True, (43, 90, 56)),
            ("+ cors.json 78/100", 12, False, TINTA),
            ("", 8, False, TINTA),
            ("Reforce primeiro", 12, False, TINTA),
            ("resposta-salva.http", 12, True, TINTA),
            ("(20/100 — Ruína)", 12, False, TINTA),
            ("", 8, False, TINTA),
            ("sem rede · 127.0.0.1", 11, False, (93, 74, 42)),
        ]
        y = y0 + 22
        for texto, tam, negrito, cor in linhas:
            if texto:
                d.text((x0 + 14, y), texto, font=fonte(tam, negrito=negrito),
                       fill=cor, anchor="lm")
            y += tam + 3
    return img


def logo_svg():
    return """<svg xmlns="http://www.w3.org/2000/svg" width="820" height="200" viewBox="0 0 820 200" role="img" aria-label="ARA 460 Muralha">
<rect width="820" height="200" fill="#232a42"/>
<circle cx="742" cy="42" r="20" fill="#e8dcc0"/><circle cx="733" cy="35" r="17" fill="#232a42"/>
<g fill="#8d8577" stroke="#5d564a" stroke-width="3">
<rect x="52" y="66" width="86" height="104"/><rect x="682" y="66" width="86" height="104"/>
<rect x="130" y="96" width="560" height="74"/>
</g>
<g fill="#8d8577" stroke="#5d564a" stroke-width="2">
<rect x="52" y="44" width="20" height="24"/><rect x="85" y="44" width="20" height="24"/><rect x="118" y="44" width="20" height="24"/>
<rect x="682" y="44" width="20" height="24"/><rect x="715" y="44" width="20" height="24"/><rect x="748" y="44" width="20" height="24"/>
<rect x="170" y="74" width="24" height="24"/><rect x="240" y="74" width="24" height="24"/><rect x="556" y="74" width="24" height="24"/><rect x="626" y="74" width="24" height="24"/>
</g>
<rect x="84" y="92" width="22" height="40" rx="11" fill="#f2c14e"/>
<rect x="714" y="92" width="22" height="40" rx="11" fill="#f2c14e"/>
<path d="M 300 96 h 58 v 62 l -29 -14 l -29 14 z" fill="#a03a28"/>
<path d="M 462 96 h 58 v 62 l -29 -14 l -29 14 z" fill="#3e7d4e"/>
<path d="M 372 118 h 76 v 34 l -38 22 l -38 -22 z" fill="#31427e" stroke="#c9a227" stroke-width="3"/>
<text x="410" y="146" text-anchor="middle" font-family="Georgia,serif" font-size="24" font-weight="bold" fill="#f7efdb">66,0</text>
<text x="410" y="52" text-anchor="middle" font-family="Georgia,serif" font-size="34" font-weight="bold" letter-spacing="3" fill="#f0e6cf">ARA 460 · MURALHA</text>
<rect y="170" width="820" height="30" fill="#232d18"/>
</svg>
"""


def main():
    os.makedirs(ASSETS, exist_ok=True)
    cena(1.0, fase=1).save(os.path.join(ASSETS, "print.png"))
    quadros = []
    total = 20
    for i in range(total):
        p = i / (total - 1)
        # Estandartes desenrolam, escudo conta até 66,0 e segura no fim.
        media = 66.0 * min(1.0, p * 1.6)
        quadros.append(cena(p, fase=i, media=media))
    quadros[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=110, loop=0)
    with open(os.path.join(ASSETS, "logo.svg"), "w", encoding="utf-8") as f:
        f.write(logo_svg())
    print("assets escritos em", os.path.normpath(ASSETS))


if __name__ == "__main__":
    main()
