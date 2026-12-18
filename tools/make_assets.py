#!/usr/bin/env python3
import json, os
from PIL import Image, ImageDraw
ROOT=os.path.join(os.path.dirname(__file__),"..")
CFG=json.load(open(os.path.join(os.path.dirname(__file__),"cfg.json")))
def hx(c): return tuple(int(c[i:i+2],16) for i in (1,3,5))
def frame(t=0):
    im=Image.new("RGB",(960,540),(7,11,20)); d=ImageDraw.Draw(im); a=hx(CFG["pal"])
    d.rounded_rectangle([36,36,924,504],28,fill=(16,24,42),outline=a,width=3)
    d.text((64,60),f"ARA {CFG['n']}",fill=(160,175,205)); d.text((64,92),CFG["name"],fill=(255,255,255))
    d.text((64,126),CFG["ui"],fill=a)
    hero=CFG["hero"]
    if hero=="wafer":
        for r in range(4):
            for c in range(6):
                x,y=80+c*72,190+r*66; d.ellipse([x,y,x+54,y+54],fill=a if (r+c+t)%3 else (40,60,90),outline=(255,255,255))
    elif hero=="layers":
        for i in range(7): d.rounded_rectangle([80,180+i*40,80+520-i*55+(t*8 if i==t%7 else 0),206+i*40],10,fill=a if i%2==0 else (90,110,150))
    elif hero=="poster":
        for i,w in enumerate([150,260,150]): x=80+i*210; d.rounded_rectangle([x,180,x+w,430],16,fill=a if i==1 else (45,65,100))
    elif hero=="badge":
        d.ellipse([180,175,440,435],outline=a,width=10); d.ellipse([255,250,365,360],fill=a)
    elif hero=="ribbon":
        d.line([70,320,650,320],fill=a,width=8)
        for i in range(7): x=80+i*92; d.ellipse([x,300-(18 if i==t%7 else 0),x+40,340-(18 if i==t%7 else 0)],fill=a)
    else:
        for i in range(6):
            x,y=80+(i%3)*190,180+(i//3)*140; d.rounded_rectangle([x,y,x+160,y+115],18,fill=a if i==t%6 else (45,65,100))
    d.rounded_rectangle([660,180,880,430],20,fill=(10,16,30),outline=(80,95,130))
    d.text((690,205),"EN · PT · ES",fill=a); d.text((690,250),str(CFG["score"]),fill=(255,255,255)); d.text((690,285),"score / nota",fill=(160,175,205))
    d.text((690,350),f"127.0.0.1:{CFG['n']*10}",fill=(160,175,205))
    d.rounded_rectangle([64,470,64+ (t+1)*90,486],8,fill=a)  # progress
    return im
os.makedirs(os.path.join(ROOT,"assets"),exist_ok=True)
frame(2).save(os.path.join(ROOT,"assets","print.png"))
frames=[frame(t) for t in range(8)]
frames[0].save(os.path.join(ROOT,"assets","demo.gif"),save_all=True,append_images=frames[1:],duration=220,loop=0)
open(os.path.join(ROOT,"assets","logo.svg"),"w").write(f'<svg xmlns="http://www.w3.org/2000/svg" width="160" height="160" viewBox="0 0 160 160"><rect width="160" height="160" rx="36" fill="#0b1220"/><circle cx="80" cy="70" r="38" fill="none" stroke="{CFG["pal"]}" stroke-width="10"/><text x="80" y="138" text-anchor="middle" fill="#fff" font-family="sans-serif" font-size="22">{CFG["n"]}</text></svg>\n')
print("assets ok")
