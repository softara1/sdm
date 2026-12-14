"""Regenerate installer PNGs from the exact app's source motifs. Needs ImageMagick with SVG support."""
from pathlib import Path
import re, subprocess

HERE = Path(__file__).resolve().parent
src = (HERE.parents[2] / 'crates/app/src/app/reference.rs').read_text()
def rgb(vals):
    return '#' + ''.join(f'{int(v):02x}' for v in vals.split(','))
def constant(name):
    return rgb(re.search(rf'const {name}: C = C::from_rgb\(([^)]+)\)', src)[1])
NAVY, BLUE, PAPER, PALE = map(constant, ('NAVY','BLUE','PAPER','PALE'))
INK, LINE = map(constant, ('INK','LINE'))
part = src.split('fn original_rocket(',1)[1].split('fn sudan_flag(',1)[0]
bolt = src.split('fn download_mark(',1)[1].split('fn original_rocket(',1)[0]

def fs(v): return f'{float(v):g}'
def polygons(code, colors):
    result=[]
    for pts, col, alias in re.findall(r'&\[(.*?)\],\s*(?:C::from_rgb\(([^)]+)\)|(rim|deep))', code, re.S):
        pairs=re.findall(r'\((-?\d+\.\d+),\s*(-?\d+\.\d+)\)',pts)
        if pairs:
            path=' '.join(f'{fs(x)},{fs(y)}' for x,y in pairs)
            result.append(f'<polygon points="{path}" fill="{rgb(col) if col else colors[alias]}"/>')
    return result

r=polygons(part,{})
assert len(r)==8
for x,y,rad,col in re.findall(r'circle_filled\(at\(([^,]+),\s*([^)]+)\), size \* ([^,]+), C::from_rgb\(([^)]+)\)\)',part):
    r.append(f'<circle cx="{x}" cy="{y}" r="{rad}" fill="{rgb(col)}"/>')
assert len(r)==11
rocket='<g transform="rotate(-45)">'+''.join(r)+'</g>'
colors={key:rgb(re.search(rf'let {key} = C::from_rgb\(([^)]+)\)',bolt)[1]) for key in ('rim','deep')}
b=[]
for x1,y1,x2,y2,col in re.findall(r'line\(([-.\d]+), ([-.\d]+), ([-.\d]+), ([-.\d]+), (rim|deep)\)',bolt):
    b.append(f'<path d="M{x1},{y1} L{x2},{y2}" stroke="{colors[col]}" stroke-width=".135" stroke-linecap="round"/>')
b+=polygons(bolt,colors)
assert len(b)==7
mark=''.join(b)

def save(name,w,h,inner,defs='',sizes=None):
    vec=f'<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" viewBox="0 0 {w} {h}"><defs>{defs}</defs>{inner}</svg>\n'
    svg=HERE/f'{name}.svg'; svg.write_text(vec)
    for label,pw,ph in ([('',w,h)] if sizes is None else sizes):
        png=HERE/f'{name}{label}.png'
        subprocess.run(['magick','-background','none','-density',str(round(96*pw/w)),str(svg),'-resize',f'{pw}x{ph}!','-strip',f'PNG32:{png}'],check=True)

def star(x,y,r):
    return f'<path fill="#ffffff" opacity=".77" d="M{x},{y-r} q0,{r} {r},{r} q{-r},0 {-r},{r} q0,{-r} {-r},{-r} q{r},0 {r},{-r}Z"/>'

def gradient(name, colors, endx='1',endy='1'):
    return f'<linearGradient id="{name}" x2="{endx}" y2="{endy}">'+''.join(f'<stop offset="{i}" stop-color="{c}"/>' for i,c in colors)+'</linearGradient>'

# Full-height bookend panel, and a restrained, mirrored-safe blue frame behind native controls.
# Typography shown in the review preview is native text, except this locale-neutral SDM mark.
hero=gradient('hero',[(0,NAVY),(.58,'#0e4899'),(1,BLUE)])
light=gradient('light',[(0,'#bdd9ff'),(.52,'#deedff'),(1,'#91c6ff')])
waves='<path d="M-15 153Q38 155 94 99T180 62V315H-15Z" fill="#197fed" opacity=".55"/><path d="M-12 173Q38 174 83 129T183 82V315H-12Z" fill="#34a7fb" opacity=".61"/>'
book=f'''<rect width="164" height="314" fill="url(#hero)"/>{waves}
<path d="M0 270Q76 215 171 207V315H0Z" fill="url(#light)"/>
<circle cx="82" cy="66" r="28" fill="#0b2d66" stroke="#5eb5ff" stroke-opacity=".55"/>
<g transform="translate(82 65) scale(40)">{mark}</g>
<text x="82" y="123" text-anchor="middle" font-family="DejaVu Sans" font-size="28" font-weight="bold" fill="white">SDM</text>
<path d="M64 135H100" stroke="#81c6ff" opacity=".9" stroke-linecap="round" stroke-width="2"/>
<circle cx="76" cy="224" r="48" fill="#d6e9ff" opacity=".78"/>
<circle cx="76" cy="224" r="53" stroke="#dbedff" fill="none" stroke-dasharray="1 4"/>
{star(24,211,4)}{star(127,185,8)}{star(125,240,5)}
<g transform="translate(77 222) scale(91)">{rocket}</g>
<path d="M0 276 Q13 263 27 277 Q35 255 56 271 Q73 275 78 288 Q92 267 112 277 Q123 262 143 274 Q155 271 164 280V314H0Z" fill="#edf6ff" opacity=".77"/>
<path d="M0 299Q44 281 82 299T164 290V314H0Z" fill="white" opacity=".63"/>
<path d="M0 311H164V314H0Z" fill="#2575df"/>'''
save('wizard',164,314,book,hero+light,[('-low',246,471),('-high',574,1099)])
small=f'<rect x="1" y="1" width="58" height="58" rx="12" fill="url(#hero)"/><path d="M1 48Q18 47 36 36Q48 31 59 28V47Q59 59 46 59H15Q1 59 1 48Z" fill="#174eac"/><g transform="translate(30 28) scale(41)">{mark}</g>'
save('small',60,60,small,hero,[('-low',78,78),('-high',156,156)])
# Transfer the app's curved ribbon geometry to SVG, with gentler shading for small sizes.
from math import sin, pi
flag_src=src.split('fn sudan_flag(',1)[1].split('pub(super) const ARABIC_CAPTION_H',1)[0]
flag_colors=[rgb(v) for v in re.findall(r'C::from_rgb\(([^)]+)\)',flag_src)]
ink_red, ink_black, _shade, ink_green=flag_colors
band_colors=[ink_red,'#ffffff',ink_black]
def values(name):
    return [float(v) for v in re.search(rf'let {name} = \[([^]]+)\]', flag_src)[1].split(',')]
tips,insets=map(values,('tips','insets'))
def flag_y(u,t): return .265+.72*t-.29*sin(u*pi/2)
def flag_xy(band,u,v):
    t=(band+v)/3; half=v/.52 if v<.52 else (1-v)/.48
    rounded=half*half*(3-2*half)
    fly=tips[band]+(tips[band+1]-tips[band])*v-insets[band]*rounded
    return .105*t*(1-u)+fly*u,flag_y(u,t)
def polygon(pts, fill):
    return '<polygon fill="'+fill+'" points="'+' '.join(f'{x:.5f},{y:.5f}' for x,y in pts)+'"/>'
flag=''
for band,color in enumerate(band_colors):
    cells=[flag_xy(band,i/36,0) for i in range(37)]+[flag_xy(band,1,j/32) for j in range(1,33)]+[flag_xy(band,i/36,1) for i in range(35,-1,-1)]
    flag+=polygon(cells,color)
flag+=polygon([(0,flag_y(0,0)),(.105,flag_y(0,1)),(.318,.53)],ink_green)
# Keep the artwork out of page text and the buttons: stock notebook ends at y314,
# and navigation begins at y327 in Inno 6.7.3's reference 497×360 layout.
# Centered so the flag is not mirrored even when the Arabic controls are flipped.
flag_in_frame=f'<g transform="translate(232.5 314.7) scale(32 11.7)">{flag}</g>'

back=f'''<rect width="497" height="360" fill="{PAPER}"/><rect width="497" height="4" fill="url(#hero)"/>
<path d="M0 5H497V72Q399 51 310 60Q189 74 0 69Z" fill="#edf4ff"/>
<path d="M0 62Q114 75 235 61T497 69V79H0Z" fill="#e2eeff" opacity=".7"/>
<path d="M0 325H497V360H0Z" fill="#eaf2ff"/>
<path d="M0 325H497" stroke="{LINE}"/>
<path d="M0 356H497V360H0Z" fill="url(#hero)"/>{flag_in_frame}'''
save('frame',497,360,back,hero,[('-low',596,432),('-high',1491,1080)])

# Separate vector used by the larger illustrative preview. The installer uses frame PNGs.
save('flag',100,46,f'<g transform="scale(100 46)">{flag}</g>',sizes=[])
