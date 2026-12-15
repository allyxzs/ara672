#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 672.

Cena: cockpit de avião — painel escuro rebitado, 4 instrumentos
redondos com ponteiro = variação vs período anterior (Vendas +23,68%,
Pedidos +21,78%, Conversão +19,73%, Devoluções -14.14%), horizonte
artificial com a série de Vendas e plaquetas gravadas. O GIF faz os
ponteiros varrerem do repouso até a leitura, como no ligar do painel.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
LARG, ALT = 820, 460

FUNDO = (13, 16, 19)
PAINEL = (32, 38, 44)
BORDA = (61, 71, 80)
REBITE = (69, 79, 87)
MOSTRADOR = (16, 20, 24)
LATAO = (200, 178, 128)
CREME = (232, 226, 208)
CINZA = (154, 165, 173)
AMBAR = (240, 180, 41)
VERDE = (87, 196, 106)
VERMELHO = (214, 69, 65)
CEU = (46, 95, 122)
TERRA = (107, 74, 43)

# (nome, instrumento, variação %, total)
INSTRUMENTOS = [
    ("VENDAS", "horizonte", 23.68, "632 R$ mil"),
    ("PEDIDOS", "altímetro", 21.78, "9.310 un"),
    ("CONVERSÃO", "velocímetro", 19.73, "17,6%"),
    ("DEVOLUÇÕES", "velocímetro", -14.14, "25,5%"),
]
VENDAS = [82, 88, 91, 104, 126, 141]
VENDAS_ANT = [70, 74, 79, 84, 96, 108]
MESES = ["jul", "ago", "set", "out", "nov", "dez"]


def fonte(tamanho, negrito=False):
    candidatos = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
    ]
    for caminho in candidatos:
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def ponto(cx, cy, r, graus):
    rad = math.radians(graus - 90)
    return cx + r * math.cos(rad), cy + r * math.sin(rad)


def angulo(variacao):
    return max(-50, min(50, variacao)) / 50 * 120


def fmt_pct(v):
    s = f"{v:+.2f}".replace(".", ",")
    return s + "%"


def instrumento(d, cx, cy, r, nome, tipo, variacao, total, progresso):
    d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=MOSTRADOR, outline=BORDA, width=6)
    d.ellipse([cx - r + 9, cy - r + 9, cx + r - 9, cy + r - 9], outline=LATAO, width=2)
    for g in (-120, -60, 0, 60, 120):
        d.line([ponto(cx, cy, r - 15, g), ponto(cx, cy, r - 25, g)], fill=CREME, width=3)
    for g in (-105, -90, -75):
        x, y = ponto(cx, cy, r - 20, g)
        d.ellipse([x - 3, y - 3, x + 3, y + 3], fill=VERMELHO)
    for g in (75, 90, 105):
        x, y = ponto(cx, cy, r - 20, g)
        d.ellipse([x - 3, y - 3, x + 3, y + 3], fill=VERDE)
    alvo = angulo(variacao)
    atual = -120 + (alvo + 120) * progresso
    px, py = ponto(cx, cy, r - 28, atual)
    d.line([(cx, cy), (px, py)], fill=AMBAR, width=5)
    d.ellipse([cx - 8, cy - 8, cx + 8, cy + 8], fill=(34, 40, 46), outline=LATAO, width=2)
    texto = fmt_pct(variacao * progresso) if progresso < 1 else fmt_pct(variacao)
    d.text((cx, cy + r * 0.52), texto, font=fonte(16, True), fill=AMBAR, anchor="mm")
    # Plaqueta gravada.
    d.rounded_rectangle([cx - 78, cy + r + 10, cx + 78, cy + r + 38], 3,
                        fill=(28, 33, 38), outline=LATAO, width=1)
    d.text((cx, cy + r + 20), nome, font=fonte(12, True), fill=CREME, anchor="mm")
    d.text((cx, cy + r + 33), f"{tipo} · {total}", font=fonte(10), fill=CINZA, anchor="mm")


def desenhar(progresso):
    img = Image.new("RGB", (LARG, ALT), FUNDO)
    d = ImageDraw.Draw(img)
    d.rounded_rectangle([8, 8, LARG - 9, ALT - 9], 24, fill=PAINEL, outline=BORDA, width=3)
    for x in range(36, LARG - 20, 72):
        for y in (28, ALT - 28):
            d.ellipse([x - 4, y - 4, x + 4, y + 4], fill=REBITE, outline=MOSTRADOR)
    d.text((36, 36), "ARA 672 — Dashboard Automático", font=fonte(25, True), fill=CREME)
    d.text((36, 70), "O cockpit dos seus números: painéis montados sozinhos a partir das suas fontes.",
           font=fonte(13), fill=CINZA)
    d.ellipse([LARG - 150, 40, LARG - 134, 56], fill=VERDE, outline=MOSTRADOR, width=2)
    d.text((LARG - 126, 48), "127.0.0.1:6720", font=fonte(12), fill=CINZA, anchor="lm")
    for i, (nome, tipo, var, total) in enumerate(INSTRUMENTOS):
        instrumento(d, 118 + i * 198, 178, 74, nome, tipo, var, total, progresso)
    # Horizonte artificial com Vendas atual × anterior.
    hx, hy, hw, hh = 60, 316, 470, 104
    d.rounded_rectangle([hx, hy, hx + hw, hy + hh], 52, fill=CEU, outline=BORDA, width=5)
    d.polygon([(hx + 10, hy + 66), (hx + hw - 10, hy + 42), (hx + hw - 10, hy + hh - 10),
               (hx + 10, hy + hh - 10)], fill=TERRA)
    minimo, maximo = min(VENDAS + VENDAS_ANT), max(VENDAS + VENDAS_ANT)

    def linha(valores):
        return [(hx + 40 + i * (hw - 80) / (len(valores) - 1),
                 hy + hh - 16 - (v - minimo) / (maximo - minimo) * (hh - 34))
                for i, v in enumerate(valores)]

    ant = linha(VENDAS_ANT)
    for a, b in zip(ant, ant[1:]):
        for t in range(0, 10, 2):
            p1 = (a[0] + (b[0] - a[0]) * t / 10, a[1] + (b[1] - a[1]) * t / 10)
            p2 = (a[0] + (b[0] - a[0]) * (t + 1) / 10, a[1] + (b[1] - a[1]) * (t + 1) / 10)
            d.line([p1, p2], fill=CREME, width=2)
    atual = linha(VENDAS)
    # A linha atual "voa" conforme o progresso do GIF.
    corte = 1 + progresso * (len(atual) - 1)
    visiveis = atual[: int(corte) + 1]
    if len(visiveis) >= 2:
        d.line(visiveis, fill=AMBAR, width=4)
    d.text((hx + 22, hy + 18), "HORIZONTE · Vendas (— atual · - - anterior)",
           font=fonte(11, True), fill=CREME)
    for i, mes in enumerate(MESES):
        x = hx + 40 + i * (hw - 80) / (len(MESES) - 1)
        d.text((x, hy + hh - 12), mes, font=fonte(10), fill=CREME, anchor="mm")
    # Interruptores à direita do horizonte.
    sx = 580
    d.text((sx, hy + 6), "INTERRUPTORES", font=fonte(11, True), fill=LATAO)
    for i, rotulo in enumerate(["PONTEIROS", "COMPARATIVO", "LAYOUT AUTO"]):
        y = hy + 34 + i * 28
        d.rounded_rectangle([sx, y - 11, sx + 20, y + 11], 4, fill=MOSTRADOR, outline=BORDA, width=2)
        topo = y - 8 + (8 if progresso > 0.15 else 0)
        d.rounded_rectangle([sx + 6, topo, sx + 14, topo + 12], 4, fill=CREME)
        d.text((sx + 30, y), rotulo, font=fonte(11), fill=CREME, anchor="lm")
        d.ellipse([sx + 196, y - 5, sx + 206, y + 5],
                  fill=VERDE if progresso > 0.15 else BORDA)
    return img


def main():
    assets = os.path.join(RAIZ, "assets")
    os.makedirs(assets, exist_ok=True)
    desenhar(1.0).save(os.path.join(assets, "print.png"))
    quadros = []
    for i in range(18):
        t = i / 17
        suave = 1 - (1 - t) ** 3  # ponteiros assentam com overshoot visual leve
        quadros.append(desenhar(suave))
    quadros += [desenhar(1.0)] * 6
    quadros[0].save(os.path.join(assets, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=110, loop=0)
    print("print.png e demo.gif gerados em assets/")


if __name__ == "__main__":
    main()
