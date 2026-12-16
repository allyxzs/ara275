#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (960x540) com PIL.

Reflete a UI real: grafite escuro, acento ciano, áreas em pílulas,
cartões de vidro e números grandes da demo.
"""
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
L, A = 960, 540
FUNDO, VIDRO, BORDA = (12, 15, 18), (28, 34, 41), (90, 115, 128)
TEXTO, SUAVE, CIANO = (238, 246, 248), (143, 163, 173), (34, 211, 238)
AREAS = [("Direito · 2", False), ("Educação · 2", False),
         ("Engenharia · 2", False), ("Saúde · 3", True)]
MENTORIAS = [("Marta → Caio", "Educação · gestão de sala", "50"),
             ("Lúcia → André", "Direito · direito do consumidor", "46"),
             ("Helena → Igor", "Saúde · triagem", "45"),
             ("Renata → Pedro", "Engenharia · estruturas", "40")]
CASOS = [("Celular disputando atenção", "Caio · Marta pode ajudar"),
         ("Cobrança indevida em massa", "André · Lúcia pode ajudar"),
         ("Fila de triagem às segundas", "Igor · Helena pode ajudar"),
         ("Compatibilizar BIM com a obra", "Pedro · sem especialista")]


def fonte(tamanho, negrito=False):
    nome = "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"
    caminho = "/usr/share/fonts/truetype/dejavu/" + nome
    return ImageFont.truetype(caminho, tamanho) if os.path.exists(caminho) \
        else ImageFont.load_default()


def cena(fase):
    img = Image.new("RGB", (L, A), FUNDO)
    dr = ImageDraw.Draw(img, "RGBA")
    dr.ellipse([560, -260, 1160, 240], fill=(11, 58, 70, 130))
    dr.ellipse([-220, 330, 320, 760], fill=(22, 32, 42, 120))
    dr.text((36, 26), "ARA 275 · Profissões em Rede", font=fonte(30, True), fill=TEXTO)
    dr.text((36, 64), "Comunidades de prática por área — casos e mentorias",
            font=fonte(16), fill=SUAVE)
    for i, rotulo in enumerate(("Comunidades", "Casos", "Mentorias")):
        x = 600 + i * 112
        cor = CIANO if i == 0 else VIDRO
        dr.rounded_rectangle([x, 28, x + 104, 60], 16, fill=cor, outline=BORDA)
        dr.text((x + 52, 44), rotulo, font=fonte(12, i == 0),
                fill=(4, 34, 43) if i == 0 else SUAVE, anchor="mm")
    dr.rounded_rectangle([36, 96, 610, 504], 24, fill=VIDRO + (225,), outline=BORDA, width=2)
    for i, (valor, rotulo) in enumerate((("9", "profissionais"), ("4", "comunidades"), ("7", "casos abertos"))):
        x = 66 + i * 170
        dr.text((x, 112), valor, font=fonte(42, True), fill=(TEXTO, CIANO, TEXTO)[i])
        dr.text((x + 2, 160), rotulo, font=fonte(14), fill=SUAVE)
    x = 66
    for rotulo, ativa in AREAS:
        largura = 26 + len(rotulo) * 8
        if ativa:
            pulso = int(30 + 25 * ((fase % 6) / 5))
            dr.rounded_rectangle([x, 196, x + largura, 232], 18,
                                 fill=(34, 211, 238, 40 + pulso), outline=CIANO, width=2)
        else:
            dr.rounded_rectangle([x, 196, x + largura, 232], 18, fill=(28, 34, 41), outline=BORDA)
        dr.text((x + largura / 2, 214), rotulo, font=fonte(13, ativa),
                fill=CIANO if ativa else SUAVE, anchor="mm")
        x += largura + 10
    dr.text((66, 252), "Saúde — Helena, Igor, Sônia", font=fonte(16, True), fill=TEXTO)
    dr.text((66, 278), "2 mentores · 2 buscando · 2 casos abertos · 1 resolvido",
            font=fonte(13), fill=SUAVE)
    dr.text((66, 316), "Mentorias sugeridas", font=fonte(18, True), fill=TEXTO)
    y = 350
    for titulo, detalhe, pontos in MENTORIAS:
        dr.text((66, y), titulo, font=fonte(15, True), fill=TEXTO)
        dr.text((66, y + 21), detalhe, font=fonte(12), fill=SUAVE)
        dr.text((580, y + 2), pontos, font=fonte(20, True), fill=CIANO, anchor="ra")
        y += 40
    dr.rounded_rectangle([634, 96, 924, 504], 24, fill=VIDRO + (225,), outline=BORDA, width=2)
    dr.text((654, 116), "Casos abertos", font=fonte(18, True), fill=TEXTO)
    y = 156
    for titulo, detalhe in CASOS:
        dr.text((654, y), titulo, font=fonte(13, True), fill=TEXTO)
        dr.text((654, y + 22), detalhe, font=fonte(12), fill=CIANO)
        y += 72
    dr.text((654, 470), "127.0.0.1:2750", font=fonte(12), fill=SUAVE)
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(0).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(i) for i in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=150, loop=0)
    print("print.png e demo.gif gerados (960x540, 12 quadros)")


if __name__ == "__main__":
    main()
