"""Convert the Standard Ebooks Hamlet to Fountain.

usage: python3 -I convert.py <repository>/src/epub/text <commit> <out.fountain>
"""
import re
import sys
import xml.etree.ElementTree as ET

H = "{http://www.w3.org/1999/xhtml}"
TYPE = "{http://www.idpf.org/2007/ops}type"
BLOCKS = {"p", "div", "blockquote", "footer"}

REPOSITORY = "https://github.com/standardebooks/william-shakespeare_hamlet"


def kinds(e):
    return (e.get(TYPE) or "").split()


def tidy(s):
    # U+2060 is an invisible word joiner.
    return re.sub(r"\s+", " ", s.replace("⁠", "")).strip()


def plain(e):
    """The text of e, less endnote references."""
    if "noteref" in kinds(e):
        return ""
    return (e.text or "") + "".join(plain(c) + (c.tail or "") for c in e)


def pieces(cell):
    """The content of a table cell, in order, as ("say", line) and ("dir", text)."""
    out, line = [], []

    def flush():
        text = tidy("".join(line))
        line.clear()
        if text:
            out.append(("say", text))

    def walk(e):
        tag = e.tag.replace(H, "")
        if "noteref" in kinds(e):
            return
        if "z3998:stage-direction" in kinds(e):
            flush()
            out.append(("dir", tidy(plain(e))))
            return
        if tag == "br":
            flush()
            return
        if tag in BLOCKS:
            flush()
        line.append(e.text or "")
        for c in e:
            walk(c)
            line.append(c.tail or "")
        if tag in BLOCKS:
            flush()

    walk(cell)
    flush()
    return out


def speakers(cell):
    names = [cell.text or ""] + [c.tail or "" for c in cell]
    return [tidy(n).upper() for n in names if tidy(n)]


def speech(names, content):
    """Fountain for one speech. Joint speakers get dual dialogue, each in full."""
    out = []
    for i, name in enumerate(names):
        out.append(name + (" ^" if i else ""))
        for kind, text in content:
            out.append(f"({text})" if kind == "dir" else text)
        out.append("")
    return out


def scene(act, section):
    h3 = section.find(H + "h3")
    number = tidy(plain(h3)).split()[-1]
    place = tidy(plain(section.find(H + "p")))
    out = [f".ACT {act}, SCENE {number}. {place}", ""]
    current = []
    for row in section.iter(H + "tr"):
        who, what = row.findall(H + "td")
        names, content = speakers(who), pieces(what)
        if names:
            current = names
            out += speech(names, content)
        elif all(kind == "dir" for kind, _ in content):
            for _, text in content:
                out += [text, ""]
        else:
            # The speech goes on after a stage direction of its own.
            if not current:
                sys.exit(f"speech with no speaker in act {act}, scene {number}")
            out += speech([n + " (CONT'D)" for n in current], content)
    return out


def main(source, commit, target):
    out = [
        "Title: Hamlet",
        "Credit: by",
        "Author: William Shakespeare",
        "Source: Standard Ebooks",
        "Notice:",
        f"    Converted to Fountain from {REPOSITORY}",
        f"    at commit {commit}.",
        "    The source text is believed to be in the United States public domain. It",
        "    may still be copyrighted in other countries. Standard Ebooks and its",
        "    contributors dedicate their contributions to the worldwide public domain",
        "    under the CC0 1.0 Universal Public Domain Dedication:",
        "    https://creativecommons.org/publicdomain/zero/1.0/",
        "",
    ]
    for n, act in enumerate(["I", "II", "III", "IV", "V"], 1):
        root = ET.parse(f"{source}/act-{n}.xhtml").getroot()
        out += [f"# Act {act}", ""]
        for section in root.iter(H + "section"):
            if "z3998:scene" in kinds(section):
                out += scene(act, section)
    with open(target, "x", encoding="utf-8") as f:
        f.write("\n".join(out).rstrip("\n") + "\n")


if __name__ == "__main__":
    main(*sys.argv[1:])
