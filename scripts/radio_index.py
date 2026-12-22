#!/usr/bin/env python3
"""Makes internal/listen/radio.tsv: the episodes of the old radio series on the
Open Shelves, as the Internet Archive's items list them, each with its
transcript on Generic Radio Workshop where there is one.

    python scripts/radio_index.py <work dir> internal/listen/radio.tsv

What the work dir holds already (meta/<item>.json, series/<name>.html) is not
fetched again. Only the lists are taken; W5F plays the recordings from the
Archive itself and keeps none.
"""
import concurrent.futures as cf
import datetime
import html
import json
import os
import re
import sys
import urllib.request

# key, the Archive's item, the series on genericradio.com ("": none)
SERIES = [
    ("xminusone", "OTRR_X_Minus_One_Singles", "xminus1"),
    ("dimensionx", "OTRR_Dimension_X_Singles", "dimensionx"),
    ("suspense", "OTRR_Suspense_Singles", "suspense"),
    ("escape", "OTRR_Escape_Singles", "escape"),
    ("quietplease", "Quiet_Please", "quietplease"),
    ("lightsout", "LightsOutoldTimeRadio", "lightsout"),
    ("innersanctum", "OTRR_Inner_Sanctum_Mysteries_Singles", "innersanctum"),
    ("weirdcircle", "OTRR_Weird_Circle_Singles", ""),
    ("darkfantasy", "OTRR_Dark_Fantasy_Singles", ""),
    ("mysterioustraveler", "OTRR_Mysterious_Traveler_Singles", "mysterioustraveler"),
    ("whistler", "OTRR_Whistler_Singles", "whistler"),
    ("blackmuseum", "OTRR_Black_Museum_Singles", ""),
    ("halloffantasy", "hall_of_famtasy", ""),
    ("mercury", "TheMercuryTheatreontheAir", "mercurytheatre"),
    ("columbia", "columbia-workshop-1938-07-23-100-murder-in-the-cathedral", "columbiaworkshop"),
    ("campbell", "otr_campbellplayhouse", "campbellplayhouse"),
    ("radioworkshop", "OTRR_CBS_Radio_Workshop_Singles", ""),
    ("university", "NBC_University_Theater", ""),
    ("theatreroyal", "OTRR_Theatre_Royal_Singles", ""),
    ("johnnydollar", "OTRR_YoursTrulyJohnnyDollar_Singles", "yourstrulyjohnnnydol"),
    ("marlowe", "OTRR_Philip_Marlowe_Singles", "adventuresfophilipma"),
    ("nerowolfe", "OTRR_New_Adventures_of_Nero_Wolfe_Singles", "nerowolfe"),
    ("sherlock", "HQSherlockRathboneTCS", "sherlockholmes"),
    ("patnovak", "OTRR_Pat_Novak_Singles", ""),
    ("dragnet", "OTRR_Dragnet_Singles", "dragnet"),
    ("gunsmoke", "OTRR_Gunsmoke_Singles", "gunsmoke"),
    ("sixshooter", "OTRR_The_Six_Shooter_Singles", ""),
    ("fortlaramie", "OTRR_Fort_Laramie_Singles", ""),
]
AGENT = "w5f/0.9 (personal reader)"
SHORTEST = 10 * 60  # seconds: intros, biographies and single acts are left out
MONTHS = {m: i + 1 for i, m in enumerate("Jan Feb Mar Apr May Jun Jul Aug Sep Oct Nov Dec".split())}


def get(url, path):
    if os.path.exists(path) and os.path.getsize(path) > 100:
        return
    os.makedirs(os.path.dirname(path), exist_ok=True)
    req = urllib.request.Request(url, headers={"User-Agent": AGENT})
    with urllib.request.urlopen(req, timeout=240) as r:
        b = r.read()
    with open(path, "wb") as f:
        f.write(b)


def seconds(s):
    n = 0.0
    for part in str(s or 0).split(":"):
        n = n * 60 + float(part)
    return int(n)


# 1949-02-18, 1936-08-5, 47-02-28, 420617
DATE = re.compile(r"(?<!\d)(?:(?:19)?([3-6]\d)-(\d\d)-(\d\d?)(?!\d\d-)|([3-6]\d)(\d\d)(\d\d)(?!\d))")


def date_of(name):
    for m in DATE.finditer(name):
        y, mo, d = (m.group(1), m.group(2), m.group(3)) if m.group(1) else (m.group(4), m.group(5), m.group(6))
        # XMinusOne55-05-01002TheParade: the number runs on after the day.
        for day in (d, d[:1]):
            try:
                return datetime.date(1900 + int(y), int(mo), int(day)).isoformat()
            except ValueError:
                continue
    return ""


SMALL = {"a", "an", "and", "as", "at", "by", "for", "from", "in", "of", "on", "or", "the", "to", "with"}


def title_of(raw):
    t = html.unescape(raw).replace("_", " ")
    t = re.sub(r"(?i)(\.mp3)+$", "", t)
    t = re.sub(r"(?i)\s*\((?:recorded|unedited|reused|repeat of|December 22)[^)]*\)", "", t)
    t = re.sub(r"\s*\((?:\d+-\d+)\).*$", "", t)                         # (128-44) 28455 30m00s
    m = None
    for m in DATE.finditer(t):
        pass
    if m:
        t = t[m.end():]
    t = re.sub(r"^\s*[-\u2013]?\s*(?:-?\(?(?:ep(?:isode)?\s*)?\d{1,3}\)?-?\s*[-).]?\s+)", " ", " " + t.strip() + " ")
    t = re.sub(r"^\s*(?:BlackMuseum-)?(?:\d\d-)?", "", t).strip(" -\u2013")
    t = re.sub(r"(?i)^(?:Dimension X|Columbia Workshop|Mercury Theat\w+|Weird Circle|Black ?Museum)\s*", "", t).strip(" -")
    t = re.sub(r"^(?:4x-xx-xx\s*)?(?:ep\s*\d+|\(\d+\)|\d{2,3})\s*(?=\D)", "", t).strip(" -")
    if " " not in t:
        t = re.sub(r"(?<=[a-z,.!?])(?=[A-Z0-9])|(?<=[A-Z])(?=[A-Z][a-z])", " ", t)
    t = re.sub(r"\s+AF\w+$", "", t)
    # -Raymond Lawrence- at the end is who plays in it.
    t = re.sub(r"\s+-([^-]+)-?$", r" (\1)", t) if re.search(r"\s-\w", t) else t
    t = re.sub(r"\){2,}$", ")", t)
    words = re.sub(r"\s+", " ", t).strip().split(" ")
    out = [w.lower() if i and w.lower() in SMALL and words[i - 1][-1:] not in "-:" else w for i, w in enumerate(words)]
    return " ".join(out)


def key_of(title):
    t = re.sub(r"\([^)]*\)", "", title.lower()).replace("&", "and").replace("'", "").replace("\u2019", "")
    return re.sub(r"^(the|a|an)(?=[a-z0-9])", "", re.sub(r"[^a-z0-9]", "", re.sub(r"^(the|a|an) ", "", t)))


def main():
    work, out = sys.argv[1], sys.argv[2]
    jobs = []
    for key, item, name in SERIES:
        jobs.append((f"https://archive.org/metadata/{item}/files", f"{work}/meta/{item}.json"))
        if name:
            jobs.append((f"https://www.genericradio.com/series/{name}", f"{work}/series/{name}.html"))
    with cf.ThreadPoolExecutor(3) as ex:
        list(ex.map(lambda j: get(*j), jobs))

    lines, total, withtext = [], 0, 0
    for key, item, name in SERIES:
        scripts = []
        if name:
            page = open(f"{work}/series/{name}.html", encoding="utf-8", errors="replace").read()
            for when, show, t in re.findall(r"<tr><td>([^<]*)</td><td><a href='/show/(\w+)'>([^<]+)</a>", page):
                m = re.match(r"(\w{3}) (\d\d) (\d{4})", when.strip())
                day = f"{m.group(3)}-{MONTHS[m.group(1)]:02d}-{m.group(2)}" if m and m.group(1) in MONTHS else ""
                scripts.append((day, key_of(html.unescape(t)), show))
        eps, seen = [], set()
        for f in json.load(open(f"{work}/meta/{item}.json", encoding="utf-8"))["result"]:
            fn = f["name"]
            if not fn.lower().endswith(".mp3") or f.get("source") != "original" or seconds(f.get("length")) < SHORTEST:
                continue
            when = date_of(fn) or date_of(f.get("title") or "")
            title = title_of(f.get("title") or fn)
            if len(re.sub(r"\W", "", title)) < 2 or "(#" in title or title.startswith("/"):
                title = title_of(fn)
            if not title or re.search(r"(?i)\baudition\b|\bremembered$|\brehearsal\b|\bbiography\b|\bact \d\b", title + fn):
                continue
            k = (when, key_of(title))
            if k in seen:
                continue
            seen.add(k)
            text = ""
            for day, tk, show in scripts:
                if day and day == when:  # a series has one play an evening
                    text = show
                    break
                if tk == k[1]:  # the same play, on another evening
                    text = show + "~"
            eps.append((when or "9999", fn, title, when, seconds(f["length"]), text))
        eps.sort()
        lines.append(f"#{key}\t{item}")
        for _, fn, title, when, secs, text in eps:
            lines.append("\t".join([fn, title, when, str(secs), text]))
        n = sum(1 for e in eps if e[5])
        total, withtext = total + len(eps), withtext + n
        print(f"{key:20} {len(eps):4} episodes, {n:3} of {len(scripts):3} transcripts, undated {sum(1 for e in eps if not e[3])}")
    with open(out, "w", encoding="utf-8", newline="\n") as f:
        f.write("\n".join(lines) + "\n")
    print(total, "episodes,", withtext, "with a transcript,", os.path.getsize(out) // 1024, "KB")


main()
