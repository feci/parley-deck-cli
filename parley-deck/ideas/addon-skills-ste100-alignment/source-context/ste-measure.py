#!/usr/bin/env python3
"""Advisory STE100 measure for markdown prose. Heuristic only; skips exempt spans."""
import re, sys, os

def prose_paragraphs(text):
    text = re.sub(r'\A---\n.*?\n---\n', '', text, flags=re.S)          # frontmatter
    text = re.sub(r'```.*?```', '', text, flags=re.S)                   # fences
    text = re.sub(r'`[^`\n]*`', 'CODE', text)                           # inline code
    text = re.sub(r'\[([^\]]*)\]\([^)]*\)', r'\1', text)                # links
    paras, cur = [], []
    for line in text.split('\n'):
        s = line.strip()
        if not s or s.startswith('#') or s.startswith('|') or re.match(r'^[-=*_]{3,}$', s):
            if cur: paras.append(' '.join(cur)); cur = []
            continue
        s = re.sub(r'^>\s*', '', s)
        if re.match(r'^([-*+]|\d+[.)])\s+', s):                         # list item = own paragraph
            if cur: paras.append(' '.join(cur)); cur = []
            s = re.sub(r'^([-*+]|\d+[.)])\s+', '', s)
        cur.append(s)
    if cur: paras.append(' '.join(cur))
    return [re.sub(r'[*_]{1,3}', '', p) for p in paras]

def sentences(p):
    parts = re.split(r'(?<=[.!?])\s+(?=[A-Z("`\[])', p)
    return [s for s in parts if len(s.split()) >= 3]

def measure(path):
    paras = prose_paragraphs(open(path, encoding='utf-8').read())
    sents = [s for p in paras for s in sentences(p)]
    n = len(sents)
    if not n: return None
    wc = [len(s.split()) for s in sents]
    joined = ' '.join(paras)
    words = max(1, len(joined.split()))
    return dict(
        file=path, sents=n,
        over20=sum(1 for w in wc if w > 20), over25=sum(1 for w in wc if w > 25), maxw=max(wc),
        longpara=sum(1 for p in paras if len(sentences(p)) > 6),
        emdash=joined.count('—'), semi=joined.count(';'),
        passive=len(re.findall(r'\b(?:is|are|was|were|be|been|being)\s+(?:\w+ly\s+)?\w+(?:ed|en)\b', joined)),
        ing=len(re.findall(r'\b\w{3,}ing\b', joined)), words=words)

rows = [m for m in (measure(p) for p in sys.argv[1:]) if m]
print(f"{'file':58} {'sent':>5} {'>20w':>5} {'>25w':>5} {'%>25':>5} {'max':>4} {'par>6':>5} {'emdash':>6} {'semi':>5} {'pass':>5} {'ing/100w':>8}")
for r in rows:
    print(f"{r['file'][-58:]:58} {r['sents']:5} {r['over20']:5} {r['over25']:5} {100*r['over25']/r['sents']:5.0f} {r['maxw']:4} {r['longpara']:5} {r['emdash']:6} {r['semi']:5} {r['passive']:5} {100*r['ing']/r['words']:8.1f}")
