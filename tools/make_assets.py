#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL, offline, deterministic)."""
import os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
ACCENT = "#ff5a4e"; ACCENT2 = "#ffb03a"; STYLE = "panel"
TITLE = "ARA 1038 — Solar Energy Guardian"; SUB = "Spot shading, soiling, inverter and storm risks early."
def font(size):
    for p in ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf","/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"):
        if os.path.exists(p): return ImageFont.truetype(p, size)
    return ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2],16) for i in (1,3,5))
def frame(w,h,prog):
    img = Image.new("RGB",(w,h),(11,15,22)); d = ImageDraw.Draw(img,"RGBA")
    for i in range(40): d.ellipse([w-320+i*4,-160+i*3,w+80,-160+400-i*2],fill=hx(ACCENT)+(6,))
    d.text((48,42),TITLE,font=font(44),fill=(238,243,250))
    d.text((48,102),SUB[:72],font=font(21),fill=(174,186,205))
    d.rounded_rectangle([48,150,w-48,h-150],radius=26,fill=(255,255,255,16),outline=(255,255,255,44),width=2)
    x0,y0,x1,y1=90,195,w-90,h-205
    if STYLE=="roof":
        for r in range(3):
            for c in range(6):
                px=x0+c*(x1-x0)//6; py=y0+r*(y1-y0)//3
                d.rounded_rectangle([px+5,py+5,px+(x1-x0)//6-5,py+(y1-y0)//3-5],radius=10,fill=(29,58,95,255),outline=hx(ACCENT)+(200,),width=2)
        sx=x0+int((x1-x0)*prog); d.ellipse([sx-26,y0-58,sx+26,y0-6],fill=hx(ACCENT2)+(255,))
    elif STYLE=="map":
        vals=[.8,1,.92,.86,.76]
        for i,v in enumerate(vals):
            px=x0+i*(x1-x0)//5; hh=int((y1-y0)*v*prog)
            d.rounded_rectangle([px+8,y1-hh,px+(x1-x0)//5-8,y1],radius=14,fill=hx(ACCENT)+(215,))
            d.text((px+22,y1-hh-34),["N","NE","CW","SE","S"][i],font=font(26),fill=(255,255,255))
    elif STYLE=="panel":
        cols=[(55,214,122),(255,196,107),(255,90,78),(255,196,107),(55,214,122)]
        for i,c in enumerate(cols):
            px=x0+i*(x1-x0)//5
            d.rounded_rectangle([px+8,y0,px+(x1-x0)//5-8,y1],radius=16,fill=(16,24,38,255),outline=(255,255,255,50),width=2)
            if prog*5>i: d.ellipse([px+28,y0+28,px+58,y0+58],fill=c+(255,))
            d.rounded_rectangle([px+34,y0+95,px+58,y0+180],radius=8,fill=hx(ACCENT)+(255,))
    else:
        pts=[]
        for i in range(41):
            x=i/40; y=1-x**8; pts.append((x0+x*(x1-x0),y1-y*(y1-y0)*prog))
        d.line(pts,fill=hx(ACCENT)+(255,),width=6)
        d.line([(x0,y1),(x1,y1)],fill=(255,255,255,90),width=2); d.line([(x0,y0),(x0,y1)],fill=(255,255,255,90),width=2)
    for i in range(3):
        px=48+i*((w-96)//3)
        d.rounded_rectangle([px,h-128,px+(w-96)//3-14,h-48],radius=18,fill=(13,20,32,255),outline=(255,255,255,36),width=2)
        d.rounded_rectangle([px+18,h-104,px+18+int(((w-96)//3-50)*prog),h-88],radius=8,fill=hx(ACCENT)+(255,))
    return img
def main():
    frame(1200,750,1.0).save(os.path.join(ROOT,"assets","print.png"))
    frames=[frame(800,500,(i+1)/16) for i in range(16)]
    frames[0].save(os.path.join(ROOT,"assets","demo.gif"),save_all=True,append_images=frames[1:],duration=110,loop=0)
    print("assets ok")
if __name__=="__main__": main()
