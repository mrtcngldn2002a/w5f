#!/usr/bin/env python3
"""Regenerate internal/discover/pg_plays.tsv from Project Gutenberg's catalogue.

    python scripts/pg_plays.py [pg_catalog.csv.gz]

The single plays in English of the dramatists named below, for the Open
Shelves (the owner, 2026-12-22); without an argument the catalogue (5 MB) is
downloaded. Collections, operas, criticism and plays for children are left
out: a draw opens one play, whole. Each line: book, title, author.
"""
import csv
import gzip
import io
import os
import re
import sys
import unicodedata
import urllib.request

FEED = "https://www.gutenberg.org/cache/epub/feeds/pg_catalog.csv.gz"
OUT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "internal", "discover", "pg_plays.tsv")

# Family names, with a first name where others share it.
WRITERS = """Aeschylus; Sophocles; Euripides; Aristophanes; Menander; Plautus; Terence; Seneca; Kalidasa; Tagore; Shakespeare;
Marlowe, C; Jonson, B; Kyd; Webster, J; Webster, A; Middleton, T; Dekker; Ford, J; Beaumont, F; Fletcher, J; Massinger; Heywood, T; Chapman, G;
Tourneur; Marston, J; Lyly; Greene, R; Peele; Shirley, J; Dryden; Congreve; Wycherley; Farquhar; Etherege; Behn; Otway; Vanbrugh; Centlivre;
Cibber, C; Rowe, N; Addison; Gay, J; Fielding, H; Lillo; Sheridan, R; Goldsmith; Byron; Shelley, P; Shelley, M; Boucicault; Robertson, T;
Gilbert, W; Pinero; Jones, H; Wilde; Shaw, B; Barrie; Galsworthy; Granville-Barker; Barker, H; Hankin; Houghton, S; Masefield; Maugham; Milne;
Drinkwater; Bennett, A; Zangwill; Phillips, S; Synge; Yeats; Gregory; Dunsany; Martyn, E; Colum; Robinson, L; Joyce; Moore, G;
O'Neill, E; Glaspell; Millay; Dell, F; Kreymborg; MacKaye, P; Moody, W; Crothers; Fitch, C; Belasco; Howells; Hurston; Kaufman, G;
Tyler, R; Dunlap; Gale, Z; Davis, O; Dreiser; Anderson, S; Rice, E; Molière; Racine, J; Corneille; Voltaire; Marivaux; Beaumarchais; Regnard;
Lesage; Le Sage; Musset; Hugo; Dumas, A; Rostand; Maeterlinck; Brieux; Becque; Hervieu; Curel; Claudel; Rolland; Scribe; Sardou; Augier;
Mirbeau; Lessing; Goethe; Schiller; Kleist; Grillparzer; Hebbel; Hauptmann; Sudermann; Schnitzler; Wedekind; Hofmannsthal; Kaiser, G; Toller;
Büchner; Holberg; Ibsen; Bjørnson; Strindberg; Heiberg; Benavente; Echegaray; Calderón; Vega; Martínez Sierra; Pérez Galdós; Quintero;
Álvarez Quintero; Goldoni; Gozzi; Alfieri; Metastasio; Pirandello; D'Annunzio; Giacosa; Gogol; Pushkin; Ostrovsky; Turgenev; Tolstoy, L; Tolstoy, A;
Chekhov; Gorky; Andreyev; Evreinov; Griboyedov; Čapek; Molnár; Wyspiański; Krasiński; Asch; Pinski; An-Ski; Peretz; Heijermans; Vondel"""
RUN_TOGETHER = {"33085"}  # its lines are one paragraph
LEFT_OUT = re.compile(r"\b(plays|comedies|tragedies|dramas|works|volume|vol\.|poems|selections|index|complete|masterpieces|sonnets|"
                      r"concordance|notes on|introduction to|story of|tales|stories|essays?|letters|fragments?|criticism|libretto)\b", re.I)
NOT_PLAY = re.compile(r"history and criticism|criticism and interp|-- stories, plots|children's plays|juvenile|librettos|operas|biography|"
                      r"translations into (french|german|latin)|dictionaries|short stories|fiction\b", re.I)


def plain(s):
    return "".join(c for c in unicodedata.normalize("NFKD", s) if not unicodedata.combining(c)).replace("ø", "o").lower()


def names(author):
    """"Wilde, Oscar, 1854-1900" is "Oscar Wilde"."""
    first = re.sub(r"\s*\[[^\]]*\]|\s*\([^)]*\)", "", author.split(";")[0])
    parts = [p.strip() for p in first.split(",") if p.strip() and not re.search(r"\d", p)]
    return " ".join(reversed(parts[:2]))


def main():
    if len(sys.argv) > 1:
        raw = open(sys.argv[1], "rb").read()
    else:
        raw = urllib.request.urlopen(FEED, timeout=300).read()
    csv.field_size_limit(10 ** 8)
    who = [plain(w.strip()) for w in WRITERS.replace("\n", " ").split(";")]
    seen, out = set(), []
    for r in csv.DictReader(io.TextIOWrapper(gzip.GzipFile(fileobj=io.BytesIO(raw)), encoding="utf-8")):
        if r["Type"] != "Text" or r["Language"] != "en" or "Plays/Films/Dramas" not in r["Bookshelves"] and "One Act Plays" not in r["Bookshelves"]:
            continue
        if NOT_PLAY.search(r["Subjects"]) or not re.search(r"drama|plays|comed|traged|farce", r["Subjects"], re.I):
            continue
        title = re.split(r"[\r\n]+", r["Title"].strip())[0]
        author = plain(r["Authors"].split(";")[0])
        if r["Text#"] in RUN_TOGETHER:
            continue
        if LEFT_OUT.search(title) or not any(author.startswith(w) if "," in w else re.match(re.escape(w) + r"\b", author) for w in who):
            continue
        title = re.split(r"[:;] (?:or,? )?(?:an? |the )?(?:\w+[ -]){0,4}?(?:play|comedy|tragedy|drama|farce|tragi-?comedy|in \w+ acts?)\b", title, flags=re.I)[0].strip(" .,;:")
        key = (plain(title), author[:12])
        if key in seen:
            continue
        seen.add(key)
        out.append((int(r["Text#"]), title, names(r["Authors"])))
    out.sort()
    with open(OUT, "w", encoding="utf-8", newline="\n") as f:
        for n, t, a in out:
            f.write(f"{n}\t{t}\t{a}\n")
    print(len(out), "plays")


if __name__ == "__main__":
    main()
