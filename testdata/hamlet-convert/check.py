"""Check a conversion against its source, without using the converter's code.

usage: python3 -I check.py <repository>/src/epub/text <roles.csv>

Compares each speaker's speeches and words, as script-auditor counts them, with
the table cells of the source. A continued speech is a second dialogue block in
Fountain, so those are added to the expected speeches.
"""
import collections
import csv
import sys
import xml.etree.ElementTree as ET

H = "{http://www.w3.org/1999/xhtml}"
TYPE = "{http://www.idpf.org/2007/ops}type"


def spoken(e):
    kind = e.get(TYPE) or ""
    if "stage-direction" in kind or "noteref" in kind:
        return " "
    inner = (e.text or "") + "".join(spoken(c) + (c.tail or "") for c in e)
    return inner if e.tag in (H + "span", H + "abbr", H + "b") else f" {inner} "


speeches, continued, words = (collections.Counter() for _ in range(3))
for n in range(1, 6):
    root = ET.parse(f"{sys.argv[1]}/act-{n}.xhtml").getroot()
    for table in root.iter(H + "table"):
        current = []
        for row in table.iter(H + "tr"):
            who, what = row.findall(H + "td")
            names = [t.strip().upper() for t in who.itertext() if t.strip()]
            count = len(spoken(what).replace("⁠", "").split())
            if names:
                current = names
                speeches.update(names)
            elif count:
                continued.update(current)
            for name in current if names or count else []:
                words[name] += count

with open(sys.argv[2], newline="", encoding="utf-8") as f:
    rows = list(csv.reader(f))
print("columns:", rows[0])
got = {r[0]: (int(r[2]), int(r[1])) for r in rows[1:]}
want = {k: (speeches[k] + continued[k], words[k]) for k in speeches}
bad = 0
for name in sorted(set(got) | set(want)):
    if got.get(name) != want.get(name):
        bad += 1
        print(f"{name}: parsed {got.get(name)}, source {want.get(name)}")
print(f"{len(want)} speakers, {sum(speeches.values())} source speeches, "
      f"{sum(continued.values())} continued, {sum(words.values())} words, {bad} differ")
