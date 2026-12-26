#!/usr/bin/env python3
"""Writes the README and the set-up guide from one smitten doc, guide/smitten-guide,
and makes its PDF. With --check it writes nothing, and exits 1 when a file is not what the doc gives.
smitten exports the doc as Markdown; this cuts that at its main sections, one file each, and fits the
links and pictures to where each file sits. --into <folder> writes under another folder, for a look."""
import datetime, json, os, re, subprocess, sys, tempfile

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
DOC = "smitten-guide"
FILES = {"smitten": "README.md", "Setting up your computer": "internal/manual/setup.md"}
REPO = "https://github.com/atljoseph/smitten/blob/main/"
PICTURES = ("art", "examples/pages")
PER_ROW, HEIGHT = 4, 190  # the table of pictures

env = dict(os.environ, PATH=os.path.expanduser("~/.local/bin") + os.pathsep + os.environ["PATH"])
with open(os.path.join(ROOT, "guide", DOC, "v1/manuscript.smit.json"), encoding="utf-8") as f:
    day = datetime.datetime.fromisoformat(json.load(f)["date"] + "T12:00:00+00:00")
env["SOURCE_DATE_EPOCH"] = str(int(day.timestamp()))  # or the PDF changes on every run


def run(*args, text=None):
    p = subprocess.run(args, cwd=ROOT, env=env, input=text, capture_output=True, encoding="utf-8")
    if p.returncode:
        sys.exit(f"guide: {' '.join(args[:6])} failed:\n{p.stderr}")
    return p.stdout


def plain(x):
    """The words of an inline list."""
    if isinstance(x, list):
        return "".join(map(plain, x))
    kind, c = x["t"], x.get("c")
    if kind == "Str":
        return c
    if kind in ("Space", "SoftBreak", "LineBreak"):
        return " "
    if kind == "Code":
        return c[1]
    return plain(c[-1] if kind != "Link" else c[1]) if isinstance(c, list) else ""


def escape(s):
    return s.replace("&", "&amp;").replace("<", "&lt;").replace('"', "&quot;")


class File:
    """One file of the repo, made from the blocks of one main section."""

    def __init__(self, path, anchors):
        self.path, self.anchors = path, anchors

    def rel(self, target):
        return os.path.relpath(target, os.path.dirname(self.path) or ".").replace(os.sep, "/")

    def link(self, url):
        if url.startswith(REPO):
            return self.rel(url[len(REPO):])
        if url.startswith("#"):
            if url not in self.anchors:
                sys.exit(f"guide: {self.path} links to {url}, which is no heading of the guide")
            path, top = self.anchors[url]
            if path != self.path:
                return self.rel(path) + ("" if top else url)
        return url

    def picture(self, src):
        name = os.path.basename(src)
        for d in PICTURES:
            if os.path.exists(os.path.join(ROOT, d, name)):
                return self.rel(d + "/" + name)
        sys.exit(f"guide: {name} is in none of: {', '.join(PICTURES)}")

    def fit(self, x):
        """Links, pictures, code, quotes and lists, all the way down."""
        if isinstance(x, list):
            return [self.fit(y) for y in x]
        if not isinstance(x, dict):
            return x
        kind, c = x.get("t"), x.get("c")
        if kind == "Str":
            for a, b in ("“", '"'), ("”", '"'), ("‘", "'"), ("’", "'"):
                c = c.replace(a, b)
            return {"t": kind, "c": c}
        if kind == "Header":
            return {"t": kind, "c": [c[0] - 1, c[1], self.fit(c[2])]}
        if kind == "Link":
            if plain(c[1]) == c[2][0]:  # an address shows as itself, with no brackets
                return {"t": "RawInline", "c": ["markdown", c[2][0]]}
            return {"t": kind, "c": [c[0], self.fit(c[1]), [self.link(c[2][0]), c[2][1]]]}
        if kind == "Image":
            return {"t": kind, "c": [c[0], c[1], [self.picture(c[2][0]), c[2][1]]]}
        if kind == "CodeBlock":
            return {"t": "RawBlock", "c": ["markdown", "```\n" + c[1] + "\n```"]}
        if kind == "Table":
            pics = self.pictures(x)
            if pics:
                return pics
        if kind == "BulletList" and all(len(item) == 1 and item[0]["t"] == "Para" for item in c):
            return {"t": kind, "c": [[{"t": "Plain", "c": self.fit(item[0]["c"])}] for item in c]}
        return {k: self.fit(v) for k, v in x.items()}

    def pictures(self, table):
        """A table of linked pictures as HTML, for Markdown has no picture size; None for any other table."""
        cells = []

        def walk(x):
            if isinstance(x, list):
                for y in x:
                    walk(y)
            elif isinstance(x, dict):
                if x.get("t") == "Link":
                    cells.append(x["c"])
                elif x.get("t") in ("Str", "Code"):
                    cells.append(None)
                else:
                    walk(x.get("c"))

        walk(table)
        if not cells or not all(c and c[1][0]["t"] == "Image" for c in cells):
            return None
        out = ["<table>"]
        for at in range(0, len(cells), PER_ROW):
            row = cells[at:at + PER_ROW]
            out.append("<tr>")
            for i, (_, text, (url, _)) in enumerate(row):
                span = PER_ROW - len(row) + 1 if i == len(row) - 1 else 1
                img = text[0]["c"]
                out += [f'<td{f" colspan={chr(34)}{span}{chr(34)}" if span > 1 else ""} align="center" valign="bottom">',
                        f'<a href="{escape(self.link(url))}"><img src="{escape(self.picture(img[2][0]))}" height="{HEIGHT}"'
                        f' alt="{escape(plain(img[1]))}"><br>{escape(plain(self.fit(text[1:])).strip())}</a>', "</td>"]
            out.append("</tr>")
        return {"t": "RawBlock", "c": ["html", "\n".join(out + ["</table>"])]}


def anchor(text):
    """The anchor GitHub gives a heading."""
    return "#" + re.sub(r"[^\w\- ]", "", text.lower()).replace(" ", "-")


def build(md):
    doc = json.loads(run("pandoc", "--from", "gfm", "--to", "json", text=md))
    parts, anchors, path = {}, {}, None
    for b in doc["blocks"]:
        if b["t"] == "Header":
            text = plain(b["c"][2])
            if b["c"][0] == 2:
                path = FILES.get(text)
                if path is None and text != "Table of Contents":
                    sys.exit(f"guide: the main section {text!r} has no file in FILES")
            if path:
                anchors[anchor(text)] = (path, b["c"][0] == 2)
        if path:
            parts.setdefault(path, []).append(b)
    if set(parts) != set(FILES.values()):
        sys.exit("guide: a main section of FILES is not in the guide")
    out = {}
    for path, blocks in parts.items():
        doc["blocks"] = File(path, anchors).fit(blocks)
        text = run("pandoc", "--from", "json", "--to", "gfm", "--wrap=none", text=json.dumps(doc))
        out[path] = re.sub(r"(?m)^(\d\.)  (?=\S)", r"\1 ", text)
    return out


def main(args):
    check = "--check" in args
    into = args[args.index("--into") + 1] if "--into" in args else ROOT
    with tempfile.TemporaryDirectory() as tmp:
        config = os.path.join(tmp, "user.smit.json")
        with open(config, "w") as f:
            f.write("{}")
        export = ["go", "run", "-tags", "dev", ".", "export", DOC, "--workspace", "guide", "--config", config]
        run(*export, "--format", "md", "--out", tmp)
        with open(os.path.join(tmp, DOC, "v1", DOC + "-md", DOC + ".md"), encoding="utf-8") as f:
            files = build(f.read())
        if not check and into == ROOT:
            print(run(*export, "--format", "pdf"), end="")
    old = 0
    for path, text in files.items():
        dest = os.path.join(into, path)
        now = open(dest, encoding="utf-8").read() if os.path.exists(dest) else None
        if check:
            if now != text:
                old += 1
                print(f"{path} is not what the guide gives: change the guide, then run python3 scripts/guide.py")
            continue
        os.makedirs(os.path.dirname(dest), exist_ok=True)
        with open(dest, "w", encoding="utf-8") as f:
            f.write(text)
        print(dest)
    sys.exit(1 if old else 0)


main(sys.argv[1:])
