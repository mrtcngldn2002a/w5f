<h1 align="center">W5F // ARCHIVE NODE</h1>

<p align="center"><b>A reading terminal for the textual internet, and a personal archive.</b><br>
Built for a 2006 ASUS W5F laptop · one Go binary · portable to any OS</p>

<p align="center">
  <a href="https://github.com/mrtcngldn2002a/w5f/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/mrtcngldn2002a/w5f/ci.yml?branch=master&style=flat-square&label=tests&color=ffb000&labelColor=120c02"></a>
  <a href="https://github.com/mrtcngldn2002a/w5f/releases/latest"><img alt="latest release" src="https://img.shields.io/github/v/release/mrtcngldn2002a/w5f?style=flat-square&color=ffb000&labelColor=120c02"></a>
  <img alt="Go 1.26" src="https://img.shields.io/badge/go-1.26-ffb000?style=flat-square&labelColor=120c02">
  <img alt="platforms" src="https://img.shields.io/badge/runs_on-linux_%C2%B7_windows_%C2%B7_macOS-ffb000?style=flat-square&labelColor=120c02">
</p>

<p align="center">
  <a href="#quick-start">Quick start</a> ·
  <a href="#keys">Keys</a> ·
  <a href="#the-library">The library</a> ·
  <a href="#themes">Themes</a> ·
  <a href="#ultans-library">Ultan</a> ·
  <a href="#in-detail">In detail</a>
</p>

<p align="center"><img src="docs/screenshots/reading-room-amber.png" alt="The Reading Room in the amber theme: the side menu of rooms, what is left on the desk, today's draws and Ultan's note" width="860"></p>

Web pages, Wikidot wikis (SCP, Wanderers' Library, Backrooms), feeds, books,
web serials, comics, Usenet, Gemini and Gopher are all turned into one
document format and read with the same keys, in a terminal, on a laptop from
2006 (Core 2 Duo T7200, 2 GB RAM). Around the reader stands a library kept by
**Ultan**, the blind librarian of Gene Wolfe's *The Book of the New Sun*: he
never speaks, but leaves notes in the margin, made by rule from your own
reading.

| | |
|---|---|
| **Reads** | HTML, Wikidot, RSS/Atom, EPUB, MOBI/AZW3, FB2, PDF text, Gemini, Gopher, Usenet, Reddit, AO3, Royal Road and forum threadmarks; CBZ/CBR/CB7 comics in its own viewer |
| **Keeps** | a queue, notes, clippings and saved pages as Obsidian-friendly Markdown; searches everything you have read (SQLite FTS5) |
| **Wanders** | the Open Shelves (fifteen subjects, from strange tales and old medicine to film scripts, web comics, audiobooks, old radio and maps), deep random across every shelf and any site you add, a Daily Packet, a tarot card or an I Ching cast, the day in a book of 1864 |
| **Plays** | a solo RPG table with an oracle, your own dice, sparks, characters, threads and clocks |
| **Updates itself** | signed, with rollback; runs offline from its cache |

## Screens

<table>
  <tr>
    <td width="50%"><img src="docs/screenshots/gaming-table-green.png" alt="The Gaming Table in the green theme"></td>
    <td width="50%"><img src="docs/screenshots/tarot-day.png" alt="A tarot card in the day theme"></td>
  </tr>
  <tr>
    <td><b>The Gaming Table</b> · green phosphor<br><sub>oracle, dice and sparks beside the characters, threads and counters of a story</sub></td>
    <td><b>A tarot card</b> · day paper<br><sub>78 cards drawn for W5F, with Waite's <i>Pictorial Key</i> (1910)</sub></td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/scp-055-cold.png" alt="SCP-055 read in the cold theme"></td>
    <td><img src="docs/screenshots/iching-night.png" alt="An I Ching cast in the night theme"></td>
  </tr>
  <tr>
    <td><b>A Wikidot page</b> · cold archive<br><sub>SCP-055 by qntm (SCP Wiki, CC BY-SA 3.0), its redactions kept as blocks</sub></td>
    <td><b>An I Ching cast</b> · night red<br><sub>three coins six times, the moving lines marked, Legge's translation (1882)</sub></td>
  </tr>
</table>

<p align="center"><sub>All five themes, taken on the W5F itself: X and xterm at 1280×800, Terminus 16, 160 × 50 cells, with sample data.</sub></p>

## Quick start

Download the binary for your system from the [latest release](https://github.com/mrtcngldn2002a/w5f/releases/latest), put it on your `PATH` as `w5f`, and run it:

| System | Binary |
|---|---|
| Linux, 64-bit (the W5F laptop too) | `w5f-linux-amd64` |
| Linux, 32-bit | `w5f-linux-386` |
| Windows | `w5f-windows-amd64.exe` |
| macOS, Apple silicon (M1 and later) | `w5f-darwin-arm64` |
| macOS, Intel | `w5f-darwin-amd64` |

```sh
w5f                 # the Reading Room
w5f scp-173         # any page: an address, a shorthand, a file
w5f doctor          # checks this computer, and says how to install what is missing
w5f update          # later: the next signed release (--rollback goes back)
```

<details>
<summary><b>On a Mac</b></summary>

In Terminal (or iTerm2), for Apple silicon — on an Intel Mac, `amd64` in place of `arm64`:

```sh
mkdir -p ~/.local/bin
curl -L -o ~/.local/bin/w5f https://github.com/mrtcngldn2002a/w5f/releases/latest/download/w5f-darwin-arm64
chmod +x ~/.local/bin/w5f
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile    # once; then open a new window
w5f
```

W5F is not notarized by Apple. Fetched with `curl` as above it simply runs; a copy downloaded in a browser is stopped by Gatekeeper ("Apple could not verify…") until you clear it with `xattr -d com.apple.quarantine ~/.local/bin/w5f` (or *System Settings → Privacy & Security → Open Anyway*). A folder you can write to, as `~/.local/bin` is, lets `w5f update` replace the binary without `sudo`.

What is different on a Mac:

- **Comics** open in a browser tab: the same viewer (fit, two-page spreads, right to left, progress, Suwayomi chapters), drawn at the screen's own pixels; the same keys, and a click on the left or right half turns the page. Close the tab or press `q`; the page you were on is kept.
- **Sessions** come from Firefox, or from Chrome, Chromium, Brave or Edge: their cookie key is in the keychain, and macOS asks once whether W5F may read it (*Always Allow* spares the question). Firefox is asked first, so no question comes when it has the session.
- **The bot-check helper**: `w5f solver install` sets up Byparr as on Linux, without Xvfb (its browser runs hidden). It was added before a test on a real Mac; if it fails there, a Byparr or FlareSolverr run in Docker at `127.0.0.1:8191` is used all the same.
- **Keys**: a Mac keyboard has no home and end: `<` and `>` do the same, and its `delete` key is backspace.

</details>

Inside, the arrows move, `enter` opens, `backspace` goes back, `q` closes a page, `g` goes anywhere and `?` lists every key; `esc` twice quits. On the W5F laptop, [`platform/antix/`](platform/antix/README.md) makes the machine boot straight into W5F.

**What it needs.** A terminal of 80 × 24 or more (110 columns for the side menu), a UTF-8 locale and a font with `» ○ × │`. Everything else is optional, and `w5f doctor` names the package for this system (apt, dnf, pacman, Homebrew or winget):

| For | Install |
|---|---|
| PDFs read faster and better | Poppler's `pdftotext` (a built-in reader is used without it) |
| audiobooks and old radio | mpv |
| following comics | Java 21, for Suwayomi-Server (`w5f comics server install` fetches the server itself) |
| sites behind a bot check | Byparr or FlareSolverr on this computer (`w5f solver install` on Linux, Windows and macOS; Linux needs Xvfb) |
| stories from 100+ fiction sites as EPUB | FanFicFare (`pipx install FanFicFare`) |
| Reddit or AO3 sessions taken from a browser | Firefox, or Chromium, Chrome, Brave or Edge (Linux and macOS), signed in |
| the comics viewer | X11 on Linux; on a Mac, Windows or a Wayland desktop it opens in a browser tab |

Folders, the browser and Java can be set in `config.toml` (see *Settings* under [In detail](#in-detail)).

## Keys

The arrows only move; `enter` alone opens. Keys are read without case, so caps lock and shift change nothing and no key means one thing in lower case and another in upper; on a Turkish keyboard `ı` and `İ` are `i`, and `ğ` `ü` are `[` `]`. Commands at the `g` prompt are read without case too (`TAROT`, `LİBGEN dracula`), the words of a search kept as typed. The bottom bar follows the room and shows the keys that matter there (in the Gallery `*` and `m`, in a book `t` and `] [`, at the Gaming Table `g → roll / ask / spark`).

**Moving**

| Key | |
|:---:|---|
| `↑` `↓` | previous / next link or section — the page scrolls first when the next one is off screen, so no text is skipped |
| `←` `→` | the column to the left / right, to the nearest line (rooms are two columns wide); on a page of one column, the previous / next heading |
| `space` `b` · `pgdn` `pgup` | a screen down / up, the selection along |
| `home` `end` · `<` `>` | the first / last line of the page (`<` `>` for keyboards without home and end, as on a Mac) |
| `shift+↑` `shift+↓` | the previous / next heading |
| `f` | link hints: every link on screen gets a number; type it to open — the quick way down a long list |
| `t` · `]` `[` | contents (a book's chapters) · next / previous chapter |
| `j` `k` | a line up / down |

**Opening and leaving**

| Key | |
|:---:|---|
| `enter` | open the link · fold or unfold the section |
| `backspace` · `alt+→` | back (also `alt+←`) · forward again |
| `q` | close the page and what was opened from it, back to the room it was reached from (a room closes to the Reading Room) |
| `esc` | close the innermost thing — a pop-up, a prompt, a load; with nothing open it asks *Quit W5F?* and a second `esc` quits |
| `ctrl+q` | quit at once |

**Going places**

| Key | |
|:---:|---|
| `g` | go to: an address, `scp-173`, `w <words>` Wikipedia, `scp <words>`, any other words a web search |
| `1`…`0` `h` `l` `w` · `\` | the rooms (below) · hide the side menu |
| `x` · `p` · `c` · `i` | deep random · Daily Packet · a tarot card · an I Ching cast |
| `r` | a random page of this wiki |
| `v` · `o` · `ctrl+r` | view the page (or the selected link) in the browser · show the address · reload |

**Keeping**

| Key | |
|:---:|---|
| `/` | search everything you have read |
| `a` `e` · `n` · `y` · `s` | queue the page / enqueue the selected link · note · clip paragraphs · save a Markdown copy |
| `d` | dictionary pop-up (EN→TR) |
| `*` · `m` · `u` | star · read / unread (periodicals) · follow a serial's updates |
| `+` `-` | open / fold all sections |
| `?` | every key |

## The library

On a window of 110 columns or more the rooms stay in a side menu on the left (`\` hides it) and the page sits beside it, left-aligned, up to 112 columns; on narrower windows the page is a centred 72-column column. Most rooms are two columns wide: `←` and `→` cross between them.

| Key | Room | What is there |
|:---:|---|---|
| `1` | **The Reading Room** | what is half-read (*On the desk*), what has come in, today's draws, Ultan's note |
| `2` | **The Periodical Gallery** | shelves of feeds, unread and starred, the newest unread |
| `3` | **The Stacks** | your books, continue reading, the Internet Archive's texts, Gutenberg, Standard Ebooks, LibGen, any site you add |
| `4` | **The Serial Hall** | web serials, forum stories, AO3, weird worlds, what you follow |
| `5` | **The Picture Vault** | comics: local CBZ and folders, Suwayomi for following |
| `6` | **The Gaming Table** | the solo RPG table |
| `7` | **The Newsroom** | Usenet, read only |
| `8` | **Curiosity Cabinet** | every door of discovery: packet, deep random and your sites in it, tarot, I Ching, almanac, small web |
| `;` | **The Open Shelves** | subjects of every kind, each with a random page, its newest pieces and its sources: strange tales, folklore, the ancient world, politics, crime and disaster, voyages, kitchen and household, medicine, words, the arts, war and money, scripts and plays, set as they are on the page, web comics (xkcd, Dinosaur Comics, Gunnerkrigg Court, Stand Still. Stay Silent, Existential Comics; your place is kept, here and in the viewer), books read aloud and old radio (LibriVox's nineteen thousand recordings, and 28 series from *X Minus One* to *Suspense*, 4,700 evenings, with a transcript to read along where there is one; they play from LibriVox's and the Internet Archive's own pages, through [mpv](https://mpv.io), and none is kept) and maps and diagrams. While a recording plays you read on: `.` pauses, `shift+←` `→` move 15 seconds, `alt+↑` `↓` the volume, `g → stop` ends it, `g → listen <words>` finds another |
| `9` | **The Lectern** | the reading queue: this week, someday |
| `0` | **The Scriptorium** | notes, clippings, saved pages |
| `h` | **The Register** | the reading history |
| `l` | **Ultan's Ledger** | your reading, counted |
| `w` | **The Weeding Room** | what the library keeps on disk, and what can go |

## Themes

`g → theme` lists them; `g → theme <name>` puts one on and keeps it. The selected link carries a `»` and the theme's own colours, never the terminal's reverse video (which washed out on the W5F's yellowed panel). A test holds every theme to WCAG contrast: body text and the selected line at least 7:1, dim text and links 4.5:1.

| Theme | |
|---|---|
| `amber` | amber chrome over a dark paper page (the default) |
| `day` | dark ink on cream, for daylight and yellowed panels |
| `cold` | grey-blue, quiet, a red accent |
| `night` | reds only, for reading in the dark |
| `green` | the P1 phosphor of the old terminals |

## Ultan's library

Ultan leaves notes in the margin, italic and signed "— U.", in a voice after Wolfe's (the words are W5F's own; nothing is quoted). Every note is made by rule from your reading — never by a model, never invented — and on days with nothing to report he offers one of his sayings. In the Reading Room: how long you have been away, new chapters, a book left open for days, heavy shelves, a long queue, a reading habit. Deep random adds his note on the shelf a page came from; the Daily Packet's cover, his note on the issue.

**Ultan's Ledger** (`l`, `g → ledger`) counts your reading from `history.log`: days at the desk, pages opened and different pages over 7 days, 30 days and all told, by kind; the pages most returned to; what is left open.

**The Weeding Room** (`w`, `g → weeding`), after the librarian's word for culling a collection, shows what the library keeps on disk and how much — the page cache, the catalogue (history, periodicals, search index), the visit log, the dictionary, Suwayomi, books, comics, notes — and what can go:

- **The page cache**, emptied whole: the pages, pictures and PDF texts kept for quick and offline reading; they are fetched again when next opened. It is also kept under a limit on its own (500 MB unless `[cache] limit_mb` says otherwise; 0 keeps everything): past it, the pages read longest ago go first. Only W5F's own cache folders are touched (`http`, `smallweb`, `images`, `pdftext`, and `internet-fiction`, left by W5F v1); whatever other programs keep in the cache folder is never measured, emptied or trimmed.
- **A note, a book, a comic**, one at a time — there is no way to remove all of them together. A note leaves the notes folder; a book's file is deleted with its place in The Stacks; a comic's file (or a picture folder's pages, never the folders below it) is deleted with its place in The Picture Vault. A chapter Suwayomi downloaded is removed through Suwayomi, so it knows, and the series stays followed. What is removed leaves the search too. Removal is for good: there is no bin.
- **The desk.** *clear the desk…* under *On the desk* opens the desk, where each page or book can be set aside, or all of them at once. What is set aside stays in the history and comes back to the desk when opened again.
- **The history.** *clear the history…* on The Register empties the history and restarts the ledger, keeping the old `history.log` beside the database under a dated name. Book and serial progress, notes, the queue and the search index stay.
- **The Gaming Table's log.** *clear the log…* moves its day files into a dated folder beside it.

Nothing is removed outside W5F's own folders. Every removal and every clearing asks first, and the question's selection starts on *No*.

---

## In detail

<details>
<summary><b>Command line</b></summary>

```sh
# reading
w5f                      the Reading Room
w5f scp-173              shorthand for the SCP Wiki page
w5f w5f:random/scp       random SCP (also: tale, wl, backrooms)
w5f https://scp-wiki.wikidot.com/scp-173
w5f page.html            open a saved page
w5f --offline <target>   read from the cache only
w5f eksisozluk.com       Ekşi Sözlük: gündem, topics with entries and paging
w5f r/nosleep            Reddit (read via old.reddit; connect once, see accounts)

# periodicals and Usenet
w5f w5f:feeds            the Periodical Gallery: shelves, unread, starred, feed status
w5f sync                 refresh all feeds and followed serials (cron/timer friendly; in the reader: g → sync)
w5f feeds import x.opml  add another reader's feeds (folders become shelves; in the reader: g → opml-import <file>)
w5f feeds export [file]  your shelves as OPML (in the reader: g → opml-export [file], default ~/w5f-periodicals.opml)
w5f w5f:usenet           Usenet, read only: your groups with new posts; g → usenet <word> finds groups, news:alt.magick opens one

# books and catalogs
w5f w5f:books            The Stacks: continue reading, your books, catalogs
w5f ia                   the Internet Archive's texts, by collection (ia <words>, ia @<collection> [words])
w5f "gut lovecraft"      search Project Gutenberg (also: se <words> for Standard Ebooks)
w5f "libgen dracula"     search Library Genesis (also: lg <words>)
w5f "libgen dracula ext:epub lang:english year:1897 sort:title"
w5f "libgen-md5 <hash>"  book details and download by MD5
w5f "libgen-link <hash>" resolve a fresh direct download link
w5f libgen-status        check configured LibGen mirrors
w5f "catalog-add <address> [test word]"  add any book website to the Library (checks it first)
                                         recognises OpenSearch, OPDS (and Calibre /opds), GET and POST search forms,
                                         WordPress, Internet Archive, DSpace 7+, OJS, EPrints, MediaWiki, Blogger,
                                         "Index of /" file listings (indexed locally), and falls back to DuckDuckGo
w5f "cat <id> dracula"                   full search across all its result pages (author:… / title:…)
w5f catalogs                             manage site catalogs (re-check, remove)

# discovery
w5f x                    deep random (also: packet, tarot, iching, almanac)
w5f "add <address> [name]"   put any site anywhere: deep random, the daily packet, the
                                    periodical gallery, the worlds, the reading room, a catalog,
                                    a serial (in the reader, g → add alone takes the page)
w5f additions            what you have added, place by place
w5f "random-add <address> [shelf]"  add any site to deep random (checks it first; in the reader,
                                    g → random-add alone adds the page's site)
w5f random-sites         your sites in deep random (try, check again, remove)

# your archive
w5f "find <words>"       search everything you have read (also: press / in the reader)
w5f queue | notes | history   your reading queue, notes & clippings, history
w5f reindex              rebuild the search index (after moving or deleting the database)
w5f dict-install [zip|url]    install the pop-up dictionary (default: English–Turkish)

# accounts (stored only on this computer)
w5f reddit-login [browser]    paste your own Reddit session cookie, or take it from Chromium or Firefox
w5f ao3-login [browser]       the same for AO3
w5f reddit-logout | ao3-logout

# comics
w5f comics list|update   the local library and followed series (w5f comics for more)
w5f view [file]          the comics viewer (an X11 window on Linux, a browser tab elsewhere; --browser: the tab anywhere)

# this install
w5f doctor [--live] [--bench]   check the setup (--live: one source of each kind, --bench: speed)
w5f solver install [--yes]      install Byparr, the bot-check helper (status | start | stop | update | remove)
w5f update [--check]            install the latest signed release (--rollback goes back)
w5f dump [-w 72] [-open all] <file|url>   render as plain text (debugging, golden tests)
w5f version
```

The web reader extracts articles (Readability), keeps an on-disk cache for offline reading (`--offline`), falls back to the Wayback Machine for dead pages, inlines embedded Wikidot blocks and draws random pages via Crom (SCP, Wanderers' Library, Backrooms).

</details>

<details>
<summary><b>Discovery: deep random, the Daily Packet, the oracle, the small web</b></summary>

`x` draws a random page from every family in turn, with a line saying where it came from. The families with the most sources (textfiles, knowledge, the small web, fiction, print) come up twice as often as the others, the same family never comes twice in a row, a page shown lately is not drawn again.

- **Esoteric primary texts:** Sacred Texts (its official archive), Hermetic Library, gnosis.org, esotericarchives, The Alchemy Web Site, Early Christian Writings.
- **Knowledge:** Aeon, JSTOR Daily, Quanta, Wikipedia featured articles, Wikisource featured texts, World History Encyclopedia, the Internet Classics Archive, the 1913 Catholic Encyclopedia, English translations of the Perseus Digital Library's Greek and Roman texts.
- **textfiles.com:** every one of its directories — anarchy, drugs, hacking, phreak, sex and virus included — going down into collections (magazines, groups, BBSes) to a file.
- **The underground press:** Phrack (every issue as plain text), the Cult of the Dead Cow's t-files, The Anarchist Library, Erowid's substance vaults and Totse (closed; read from the Internet Archive's copies). Erowid sits behind a bot check, so it needs the bot-check helper to come up.
- **Folklore and myth:** Fairytalez, Ashliman, Theoi.
- **The Open Shelves** (`;`, `g → shelves`): thirteen more families, one for each subject of that room but folklore, some fifty sources in all (`internal/discover/hallsources.go`). The room opens a subject's newest pieces and draws from the subject, or from one of its sources alone; the Daily Packet has a section of them. Short notices, link lists and housekeeping posts are passed over.
- **Encyclopedic:** Britannica, English Wikipedia, the Stanford and the Internet Encyclopedias of Philosophy.
- **Weird worlds:** SCP / Wanderers' Library / Backrooms and 25 archived worlds.
- **The small web:** Wiby, ooh.directory, Kagi Small Web, the GeoCities archive (OoCities), Gemini via Cosmos, Gopher via Floodgap.
- **Internet fiction:** top-of-all-time posts of eight horror and literary subreddits (with your Reddit session), Nature's one-page science fiction (Futures: the stories before 2018, which Nature now sells, are read from the Internet Archive's copies), Creepypasta.com and SCP tales.
- **Print:** old magazines, zines and newspapers scanned by the Internet Archive (pulps such as Weird Tales, zines, the magazine rack, microfilmed newspapers). A scan is hundreds of pages, so Deep random opens a passage of a page or two at a place it picked (the same place when you come back), with a link to the whole text. The passage is made from where the scan's words stand on the page, so that the columns of a magazine or a newspaper are read one after the other, a headline over its columns stays whole and a sentence a page break cut off is joined to its rest; mastheads, advertisements and scans too dirty to read are skipped.
- **Nature:** a page of an old natural history, travel or curiosities book from the Biodiversity Heritage Library's open data (bestiaries, herbals, folklore of animals, cabinets of curiosities; a list of 4,500 English books is built in, see `scripts/bhl_index.py`), or an article of the Popular Science Monthly (1872–1915) on Wikisource.
- **Literature:** not books but what literary magazines and poetry sites keep online: The Believer (3,000 essays and interviews since 2004), Electric Literature, Words Without Borders, Poets.org and the Poetry Foundation's poems (read from the site's own search; it needs the bot-check helper).
- **Your own sites** — any you add.

Nothing is filtered by content: what a source holds may come up.

**Your own sites.** `g → random-add <address>` (alone: the site of the page you are on) tries the address once and finds how to draw a page from it — its RSS or Atom feed, its own random-page address, a walk down its links to a page of real text, or one of its links as it is — then shows the page it landed on and offers to add it; another way or another shelf is one link away. A site goes on your own shelf, *yours*, which takes its turn in the shuffle bag like a family; or joins a family (`g → random-add <address> esoteric`), where it comes up as often as each of that family's sources; or makes a shelf of any other name. `g → random-sites` lists them with *try one*, *check again* and *remove*. They are kept in `random.toml` in the data folder, which can be edited by hand:

```toml
[[site]]
name = "Hermetic notes"
url = "https://example.org/library/"
how = "walk"        # walk, feed, random or links
scope = "/library/" # walk and links: stay under this path (unset: the address's folder)
depth = 4           # walk: levels down at most
family = "occult"   # unset: yours; a family's name joins it
packet = true       # the Daily Packet has a page of it too, under "Your sites"
```

**Any site, anywhere.** `g → add` on a page (or `g → add <address> [name]`) asks where it should go, and each place tries it first and asks before it keeps anything: **Deep random** on a shelf (the check above); **the Daily Packet**, where every issue gets a page of it under *Your sites*, besides the four rotating sections; **the Periodical Gallery**, which finds the page's RSS or Atom feed, offers a shelf (*Your feeds* unless another is chosen) and fetches it at once — written to `feeds.toml`, and a feed's page has *stop following this feed*, which appends a `disabled = true` entry (built-in feeds too); **the Archived Worlds**, as containment fiction, a Backrooms offshoot or other fiction, kept in `worlds.toml` and walked into by Deep random like the others; **the Reading Room**, pinned under *Your places* (`places.toml`; `g → w5f:places` moves them up or unpins them); **the Stacks**, inspected as a site catalog; **the Serial Hall**, opened as a serial to follow with `u`. The page says where the site already is. `g → additions` lists everything added, place by place. Every removal asks first.

`p` opens today's **Daily Packet**: three unread periodicals from three different shelves (shelves and feeds not in a recent issue first), four sections that take turns through a shuffle bag — weird worlds, fiction, esoterica, folklore, essays and classics, encyclopedias, a public-domain discovery (Public Domain Review, Project Gutenberg or an old curious book of the Biodiversity Heritage Library, whose own site refuses W5F, through its Internet Archive copy), an old-internet text, the small web — and the next item of your queue. Nothing an issue showed in the last 30 days comes back, a reshuffled one's pages included — the same issue all day, `]`/`[` through it, "reshuffle", "save this issue" (Markdown in `Saved/`). Its cover carries two columns: *On this day* (the day's chapter of Chambers's *Book of Days*, 1864, opened in a clean reader page with `g → almanac`; Britannica's *On This Day*: the day's story, the featured event, two more and three birthdays; and *Today in Science History*: a scientist born that day, one who died, an event in science) and *The oracle*.

**The oracle** is a tarot card with Waite's *Pictorial Key to the Tarot* one day and an I Ching hexagram cast with three coins, with Legge's translation, the next (draw another any time: `c` or `g → tarot`, `i` or `g → iching`). Each of the 78 cards has its own picture, drawn for W5F in the manner of framed ASCII tarot decks: Waite's word for the card upright runs down its left side, reversed down its right, a sign beneath it; a reversed card's picture turns over while its words stay readable, and every card is the same size. The card's page gives the drawn way's meaning first, the other in italics, and Waite's description; a hexagram's page draws it large, bottom line first, marks the moving lines (○ old yang, × old yin), names its trigrams, shows the hexagram it turns into, and gives Legge's note on the name, the judgment, the moving lines' texts and all six. The texts come from sacred-texts once, cleaned (the book's page numbers taken out, a few scanning slips mended), and are kept: after that they read the same, offline. Every draw has its own address, so back and history bring the same card or cast.

**The small web.** `g → smallweb` lists Gemini capsules and Gopher holes; any `gemini://` or `gopher://` address opens like a page (Gemini certificates are trusted on first use and a changed one is refused; pages that ask for input are answered with `g → ? <text>`). The Small Web page also searches Wiby and Marginalia and opens Marginalia's random small sites, each with a "similar" link to steer (its text-friendly interface; when Marginalia is busy with bots it asks for a few seconds' wait, then the reader presses its continue link). `g → worlds` lists the Obscure & Archived Worlds.

**Site access.** Sacred Texts uses its official archive.sacred-texts.com religion index and stays inside a selected religion to find a text. Britannica selects readable articles from its category index. These hosts use the shared browser-compatible connection for discovery and reading, preserving the usual cache and offline behaviour. When a page is a verification wall, W5F first does what the wall asks of every visitor where it can (Anubis's small proof of work, as on Scaife; DDoS-Guard's cookie check), then asks a local bot-check helper (see *Bot-check helper* under Settings). Without one, failed requests fall through to another source. Library of Congress (Chronicling America) refuses W5F (HTTP 403) and is not used. Existing Daily Packets remain fixed until reshuffled.

</details>

<details>
<summary><b>Internet fiction</b></summary>

`g → fiction`: web serials and forum stories read like books — contents (`t`), `]`/`[`, resume, "Continue reading", `/` search — and followed for new chapters (`u`; `w5f sync` or "check now" looks for updates; `g → following`).

- **Royal Road** (`g → rr <words>`), and **SpaceBattles / Sufficient Velocity / Questionable Questing** threads with threadmarks. Questionable Questing shows on the page only with `[fiction] mature = true` in `config.toml`.
- **AO3**: its home page menu "Find your favorites", Fandoms by category with a letter index, tag / search / user / series work lists with `]`/`[` for pages and AO3's Sort and Filter as a page of links — sort, include/exclude ratings, warnings, fandoms, characters, relationships and tags, crossovers, completion, language — plus typed filters from the prompt: `g → f tag …`, `f -tag …`, `f words 1000-50000`, `f date 2024-01-01..2025-06-30`, `f q …`, `f clear`; works open as serials; `g → ao3 <words>`; the adult-content warning is shown and only your "Proceed" continues.
  - AO3 often refuses readers that are not web browsers (Cloudflare 525 / time-outs); W5F retries once, says so plainly, and offers three ways in: connect your own account (`w5f ao3-login` or `g → ao3-login`, paste your `_otwarchive_session` cookie — stored only on this computer, sent only to archiveofourown.org — then `g → fiction → My AO3` lists bookmarks, subscriptions, history and opens logged-in-only works); "save whole work (AO3 download)" on a work's page (AO3's own EPUB, one request, into the Library); and AO3 EPUBs you download in a browser, which W5F imports from your Downloads folder (`W5F_DOWNLOADS` or `downloads = "…"` under `[fiction]` in `config.toml`) on the Internet Fiction page and on `w5f sync`; a newer download of the same work replaces the book.
- **Independent WordPress serials** (`g → serial <contents or first chapter address>`; on the page: Worm, Pact, Twig, Ward, Pale, Claw, Seek, Unsong, Ra, A Practical Guide to Evil, Katalepsis, The Wandering Inn). A site's front page is read through its public WordPress post list, so serials without a contents page such as Twig list every chapter at once.
- **Weird Worlds** adds There Is No Antimemetics Division, Sarkicism, Alagadda, Dr. Wondertainment and the Serpent's Hand.
- **Reddit** posts that belong to a series (same author, same subreddit, "Part N" titles or next/previous links) get a "Series · part i of n" line and `]`/`[` through the parts. Through Redlib, NSFW posts are shown, unblurred.
- **FanFicFare bridge:** with `fanficfare` installed (`pip install FanFicFare`), `g → ffr <address>` or "save as EPUB" on a serial page puts the story into the Library.

Site logins stay with the owner.

</details>

<details>
<summary><b>Books, the Internet Archive, Library Genesis and custom catalogs</b></summary>

W5F reads EPUB, MOBI/AZW/AZW3 (Kindle, including KF8 and combo files), FB2 and `.fb2.zip`, PDF text (10 pages per chapter; uses `pdftotext` from Poppler when installed — `poppler-utils` on Debian and Fedora, `poppler` on Arch and Homebrew — otherwise a built-in reader; every PDF keeps an "external viewer" link), TXT/HTML/Markdown. A PDF linked from the web opens as text too (its first 80 pages, the file kept in the cache's `pdf` folder); a DergiPark journal's item in Periodicals opens the article's full-text PDF instead of its abstract page. DJVU, CBZ and CBR open in the external viewer. DRM-protected and KFX books are listed but not opened — W5F never removes DRM.

**The Internet Archive's texts** (`g → ia`, or *Internet Archive* in The Stacks) are browsed collection by collection: each page shows the collection's description and the collections it belongs to, its sub-collections, then its texts, 50 a page (`]` `[` through them). Above them: the order (most read, read this week, newly added, oldest, newest, title A–Z), a language (English, Turkish, Ottoman Turkish, French, German, Latin, Greek, Arabic, Persian and more), a period (before 1600 to the present), the collections inside it, and *a random text from here*. Lending-library texts, which can only be borrowed on the Archive's site, are left out until asked for. `g → ia <words>` searches all texts, `g → ia @<collection> <words>` one collection; words in the Archive's own syntax pass as written (`ia subject:alchemy AND year:[1600 TO 1700]`, `ia creator:"Blake, William"`). An item's page shows its description, its subjects, collections and author as links to more, and its public files — EPUB first, then PDFs, other ebooks and the full text read from the scans; opening one keeps it in your library and reads it at once, its place remembered.

**Library Genesis** is integrated through a native adapter of the [halfurness/libgen-cli](https://github.com/halfurness/libgen-cli) libgen.li protocol: search tables, file/edition metadata, fresh mirror-specific download keys, Referer, mirror fallback and MD5-verified downloads. EPUBs open in the reader; other supported formats follow the existing external-viewer flow. Search accepts `ext:epub,pdf`, `lang:english`, `year:1897`, `author:"Bram Stoker"`, `title:Dracula`, `publisher:Penguin`, `sort:title`, `sort:-year`, and page sizes `limit:25`, `limit:50`, `limit:100`. Filters apply to each page; follow the next-page link for more matches. The library keeps the canonical `libgen:<md5>` source, avoiding duplicate downloads across mirrors.

Optional `libgen.json` in the W5F data directory configures mirrors and default formats (the LibGen landing page displays the exact path):

```json
{"search_mirrors":["libgen.li","libgen.vg"],"download_mirrors":["libgen.li","libgen.vg"],"extension":["epub","pdf"]}
```

No separate libgen executable is required. The upstream command-line progress UI, database dump downloader and unsupported IPFS mode are not embedded.

**Custom catalogs** use a Chrome-compatible TLS/HTTP2 client, ordered browser headers and a shared cookie session. Verification pages (including HTTP 200 challenge responses and DDoS-Guard) are never stored as catalog content. `catalog-add annas-archive.gl history` selects Anna's Archive's own search and book pages; it never substitutes another catalog. No browser process is used. The client can initialize DDoS-Guard's standard cookie pixels, but cannot execute its JavaScript fingerprint challenges or solve CAPTCHAs. If the site still requires verification, W5F reports that explicitly instead of claiming there are no results. A known Anna's Archive catalog can still be saved with a clear verification warning; this does not imply that its search is currently reachable.

</details>

<details>
<summary><b>Personal layer: queue, notes, search, history</b></summary>

`/` searches everything you have read (feeds, wikis, web pages, book chapters, notes; `kafatasi` finds `kafatası`) · `a` / `e` add the page / the selected link to the reading queue · `n` note box (ctrl+s saves) · `y` clip paragraphs (↑↓, shift+↑↓ extends, enter saves) · `s` save a Markdown copy · `h` history.

Notes live in `~/Archive/Notes` (change with `W5F_NOTES` or `notes = "…"` in `config.toml` in the data folder) as Obsidian-compatible Markdown: `Queue.md`, `Notes/`, `Clippings/YYYY/MM/`, `Saved/`. The database only holds the search index and the reading history, both rebuilt by `w5f reindex`.

</details>

<details>
<summary><b>The Gaming Table (solo RPG)</b></summary>

`w5f:solo` (or `g → solo`, key `6`): what playing alone needs at hand, with every throw your own if you want it. Two columns: what is thrown (oracle, dice, sparks) on the left, what is kept on the right.

- **Oracle.** A yes/no question at one of five odds — almost certain 90, likely 75, 50/50, unlikely 25, small chance 10 — answered by a d100 at or under the chance; matching digits (11, 22 … 100) make it extreme, or a twist, and a spark comes with it. The odds follow Ironsworn's (Shawn Tomkin, CC BY 4.0). `g → ask likely Is the bridge guarded?`
- **Dice.** `g → roll 2d6+1`, `d100`, `2d20kh1` (keep the highest: advantage), `4d6kl2`. Rolling your own? Add `= 9` (the total) or `= 3 6` (each die) and W5F reads yours; a face your dice cannot show is refused. The oracle takes yours too: `… = 57`.
- **Sparks.** One or two English words from the dictionary (its English side only; `g → dict-install` first), a tarot card (Waite) or an I Ching hexagram (Legge), or a line from your own reading: a clipping, a page you read, a periodical's title. `g → spark words|word|tarot|iching|reading`.
- **Characters, threads, counters.** Characters met (`g → npc Severian — a torturer, exiled`), threads left open (`g → thread Find who burned the archive`; close, reopen or strike them out) and counters (`g → counter Health 5/5`, `Supply 3`, `Doom 0/6`; a maximum draws a track, `[##....] 2/6`, and `-` `+` stop at 0 and at the maximum). `pick one` (or `g → pick npc`, `g → pick thread`) draws a character or an open thread at random. Changes redraw the table in place, the selection staying where it was. They are kept in `solo/table.json` in the data folder.
- **Log.** Every throw, answer, spark and pick, and every thread opened or closed, with where it came from, is kept as JSON lines (a file a day) under `solo/log` in the data folder; the table shows the latest, `the whole log` the rest. *clear the log…* (it asks first) starts a new one for a new campaign, moving the old day files into a dated `solo/log-YYYYMMDD-HHMMSS` folder.

</details>

<details>
<summary><b>Comics</b></summary>

`g → comics` (key `5`).

- **Library.** CBZ, CBR, CB7 and CBT files and image folders in `~/Archive/Comics` (`W5F_COMICS` or `[folders] comics`), one folder per series.
  - `ComicInfo.xml` is used when present; natural page order.
  - Your page is kept.
  - Pictures (JPG, PNG, WebP, GIF, BMP): a folder with at least one is a comic; loose pictures at the top are "Loose images". `w5f view picture.jpg`, or opening a picture in the reader, shows its folder from that picture on.
  - PDF and DJVU open in the system viewer.
- **Following** runs on [Suwayomi-Server](https://github.com/Suwayomi/Suwayomi-Server).
  - Install: `w5f comics server install` downloads the official release and checks it against the release's checksums. Suwayomi needs Java 21.
  - W5F starts it when Comics opens and stops it when W5F closes. On the W5F laptop: about 13 s to start, 352 MB while idle.
  - Settings: headless, local only (`127.0.0.1:4567`); downloads are CBZ into `Comics/Suwayomi`; its Local source is `Comics/Local`.
  - WebView (KCEF) is Suwayomi's own setting (Server settings → Webview; on by default). The first start with it on downloads a Chromium build of 244 MB (529 MB on disk); on the W5F laptop it adds about 170 MB of memory while the server runs. Some extensions use it to get past their sites' bot checks — that is Suwayomi's feature and your choice.
  - Pages: followed series, series pages (follow, refresh, download), sources and search, downloads, extensions.
  - CLI: `w5f comics list|update|server start|stop|restart|status|update`, `w5f comics settings [group]`, `w5f comics set <setting> <value>`, `w5f comics login`.
- **Server settings** (`Comics → Server settings`): Suwayomi's own settings, grouped as its launcher's tabs (SOCKS proxy, Downloader, Conversions, Library updates, Authentication, Backup, Cloudflare, OPDS, KOReader, Sync, Database, Misc, …).
  - Read from the running server's schema, so a newer Suwayomi's settings show too; each with the default, range and meaning Suwayomi writes in its server.conf.
  - The Extension tab lists the extension stores (Suwayomi 2.4 keeps them apart from its settings), with remove and add; what W5F gives the server at start (its root directory, the WebUI off) is listed on the settings page.
  - on/off and choices are links; anything else opens a form (secrets hidden, lists as `a, b`, conversions as JSON). A change goes to the server at once (`setSettings`), is checked by the server and stays in its server.conf.
  - What W5F gives on the java command line (address, port, folders, CBZ, WebUI off, …) wins over server.conf; those are shown as W5F's and are not changed here.
  - Authentication (Basic, simple login, UI login with tokens): the form changes the server and the account W5F signs in with together, so W5F never locks itself out; when it was changed elsewhere, W5F asks for the account (`w5f:comics/login`, kept in the suwayomi folder, mode 0600).
- **Open in WebView**, as Suwayomi's own clients have it: on a source's page, a series' page, each chapter ("web") and every page a source could not load. It opens the site in Suwayomi's WebView (KCEF), shown through the server's `/api/v1/webview` page in the browser (any current browser will do: the page needs only WebSockets); a sign-in or a check for people you do there yourself stays in Suwayomi's cookies for its sources. Needs Suwayomi's WebView on (Server settings → Webview).
- **Source settings** (`Comics → Sources → settings`): a source's own settings, as its extension offers them (image quality, languages, site options). Switches, choices and multiple choices are links, text opens a form. Each Suwayomi keeps its own: a choice made on one computer is not on the other.
- **Settings sync**: `w5f comics sync <another server.conf>` compares another Suwayomi's settings (the PC launcher's `%LOCALAPPDATA%\Tachidesk\server.conf`, say) with this server's and lists the differences; `--apply` copies them and adds missing extension stores. What belongs to one computer is kept (addresses, folders, WebUI, database, accounts, the SOCKS proxy) and so are bot-check solver settings (FlareSolverr). Installed extensions and sources' own settings are not copied.
- **Update**: `check for an update` compares the installed jar with the newest release; updating downloads it, checks it against the release's checksums, stops a server W5F started and starts it again. A server W5F did not start (the launcher) is left alone.
- **Extensions.** W5F ships and pre-configures no extension repositories. You add a repository by its address and choose what to install; the rights of what a source offers are yours to mind.
- **Viewer.** `w5f view` is a full-screen X11 window, pure Go with no OpenGL. Where there is no X — a Mac, Windows, a Wayland desktop — or with `--browser`, the same viewer draws into a browser tab instead: a page served only to this computer (127.0.0.1, behind a random address) that shows each frame at the screen's own pixels and sends the keys back; a click on the left or right half turns the page. Closing the tab closes the viewer, its page kept.

  | Key | Action |
  |---|---|
  | space / b, arrows | next / previous |
  | `f` | fit page / width / height |
  | `d` | two-page spreads |
  | `r` | right to left |
  | `g` + number + enter | go to page |
  | `n` / `p` (also `]` `[`, ğ ü) | next / previous issue |
  | `q` / `esc` | back to W5F |

  Progress is saved on every page turn, and to Suwayomi for its chapters. On the laptop: about 250 ms per page turn, 66 MB.

</details>

<details>
<summary><b>Usenet</b></summary>

Read only, over NNTP (`w5f:usenet`, or `g → usenet`).

- **Server.** `freenews.netfront.net`, which lets everyone read (Eternal September now wants an account even for reading). Change it in `usenet.toml` in the data folder.
- **Groups.** Your groups show how many posts are new; a group read for the first time starts with its last 100 as new. `g → usenet <word>` finds groups on the server, with subscribe links; `news:alt.magick` opens a group.
- **Threads.** A group page lists its threads (the last 300 posts, `]` for older), newest activity first. A thread page shows its posts in order, replies indented with `›`. Quotes and signatures fold away; poems, tables and ASCII art keep their lines; web addresses are links. What you open is marked read (kept per server and group, like a .newsrc).
- **Kill file.** "hide this poster" and "hide this thread" add to `[kill]` in `usenet.toml`; posts whose subject or poster contains one of its words are not shown, and the group page says how many were hidden.
- On the laptop: about 2–3 s per page (half a second of it is connecting to the server).

</details>

<details>
<summary><b>Settings: config.toml and the environment</b></summary>

W5F needs no settings; every one is optional, and what is not set keeps the defaults below. `config.toml` lives in the data folder: `~/.local/share/w5f/` on Linux (`$XDG_DATA_HOME/w5f`), `%APPDATA%\w5f\` on Windows, `~/Library/Application Support/w5f/` on macOS. An environment variable, where there is one, wins over the file. `~` at the start of a path is the home folder.

```toml
notes = "~/Archive/Notes"        # W5F_NOTES: queue, notes, clippings, saved pages

[folders]
books = "~/Archive/Books"        # W5F_BOOKS
comics = "~/Archive/Comics"      # W5F_COMICS
downloads = "~/Downloads"        # W5F_DOWNLOADS: where AO3 EPUBs are imported from

[browser]
command = "firefox --new-window" # W5F_BROWSER; the page's address goes last

[comics]
java = "/usr/lib/jvm/java-21-openjdk-amd64/bin/java"

[fiction]
mature = true                    # show Questionable Questing

[update]
repo = "owner/w5f"

[cache]
limit_mb = 500                   # W5F's page cache; 0 keeps everything

[fetch]
solver_url = "http://127.0.0.1:8191"  # W5F_SOLVER_URL; "" turns the helper off
```

- **Folders.** Without a setting, books and comics are under `~/Archive`. The download folder is the desktop's own: on Linux the one named in `~/.config/user-dirs.dirs` (a Turkish desktop's `~/İndirilenler`), else `~/Downloads`. The older `downloads` under `[fiction]` still counts.
- **Bot-check helper** (`[fetch] solver_url`, on by default at `http://127.0.0.1:8191`): a local service with FlareSolverr's `/v1` API — Byparr or FlareSolverr — that opens a page in a real browser when a site shows W5F a verification wall (Cloudflare's "Just a moment…", or its 403 challenge). It is asked only then, for pages (not files), one page at a time, and a site it cannot open is left alone for a day; a Deep random draw asks it once at most. The status line says when it is working (it can take up to a minute; `esc` cancels). Its cookies and browser stay with it; W5F keeps only the page, cached for offline reading. W5F asks once whether to install [Byparr](https://github.com/ThePhaseless/Byparr) (~1.1 GB); declining only silences the question. Install it any time with `w5f solver install` (`--yes` for scripts), or `g → solver`. Linux amd64, Windows amd64 and macOS (Apple silicon and Intel) are supported; Linux needs Xvfb (`doctor` gives the package-manager command). W5F starts its installed helper when a page needs it or before starting Suwayomi, and stops only its own process when W5F closes. External Byparr/FlareSolverr services are reused and kept running. `w5f solver status | start | stop | update | remove` manages the helper separately; `w5f update` changes only W5F. See [solver installation](docs/solver-install.md) for verification, disk space and ownership. Nothing listening there costs nothing; `w5f doctor` says what answers. Only a helper on this computer (localhost) is used; on the W5F laptop, `platform/antix/install.sh byparr` runs Byparr as a service. HathiTrust is never sent to it. When W5F first starts Suwayomi it also sets Suwayomi's FlareSolverr to this address, once; after that the setting is yours in *Server settings → Cloudflare*.
- **Browser** (`v`, `g → browser <address>`, Suwayomi's WebView page): the configured command, else Chromium or Chrome when installed, else the system's default browser (`xdg-open`, `open`, Windows' own). `g → chromium` still works.
- **Sessions from a browser** (`g → reddit-login browser`, `g → ao3-login browser`): signed in to Reddit or AO3 in a browser, W5F takes that session from its profile — Firefox's on Linux, Windows and macOS; Chromium's or Chrome's on Linux; Chrome's, Chromium's, Brave's or Edge's on macOS, where macOS asks once whether W5F may read the browser's cookie key from the keychain (`… chromium` or `… firefox` picks one; `W5F_CHROMIUM_PROFILE`, `W5F_FIREFOX_PROFILE` point at another profile). Chrome and Edge on Windows lock their cookies; there, use Firefox or paste the cookie.
- **Java** for Suwayomi: `[comics] java`, else `JAVA_HOME`, else `java` on the `PATH`.
- **The comics viewer** (`w5f view`) is an X11 window on Linux with a desktop, and a browser tab on a Mac, on Windows and on a Wayland desktop (`--browser` asks for the tab anywhere). Over SSH or on the console, local comics open in the system's viewer.

</details>

<details>
<summary><b>Update, releases, doctor</b></summary>

- **Update.** `w5f update` installs the latest release from GitHub Releases:
  1. it checks the release signature against the key built into W5F;
  2. it checks the binary's sha256;
  3. it runs the new binary's `selftest`;
  4. only then does it swap the binaries.

  `w5f update --check` only looks; `w5f update --rollback` goes back, and running it twice returns. Only the binary changes, never data, config or notes. The repo comes from the build, or from `config.toml`:

  ```toml
  [update]
  repo = "owner/w5f"
  ```

- **Release** (developer machine):
  - Once: `go run ./cmd/w5f-release keygen`. The private key goes to `%APPDATA%\w5f-release\release.key` (Linux: `~/.config/w5f-release/`). Keep it out of the repo and back it up: without it, installed copies cannot be updated.
  - Each release: `go run ./cmd/w5f-release build -version X.Y.Z -repo owner/w5f`. Always give `-repo`, so the new binary can find the next release. This builds the five binaries (Linux amd64 and 386, Windows, macOS arm64 and amd64) and signs `dist/vX.Y.Z/`; upload every file in it as the assets of release `vX.Y.Z`. The macOS binaries cross-build from any system: Go's linker gives the arm64 one the ad hoc signature Apple silicon requires; neither is notarized.
  - Before a push: `sh scripts/secret-scan.sh`.
- **Doctor.** `w5f doctor` checks folders and config, the database and FTS5, the dictionary, the terminal, locale and font, Suwayomi's Java, and the update setup; what is missing comes with this system's install command (apt, dnf, pacman, Homebrew or winget). `--live` fetches one source of each kind; `--bench` times a 12k-word page against the 150 ms budget. Doctor only reads.
- **Laptop.** `platform/antix/` makes the W5F boot into W5F (kmscon or X); see its README.

</details>

<details>
<summary><b>Build and layout</b></summary>

Every push to master and every pull request runs [CI](.github/workflows/ci.yml): the tests (with the race detector) on Linux, macOS and Windows, `gofmt`, `staticcheck`, `govulncheck`, the secret scan, and the five binaries built — unsigned, kept for a week as the run's artifact to try a change with. Locally:

```sh
go test ./...                       # every package
go vet ./... && gofmt -l .          # what a change should pass before it goes in
go build -o bin/w5f ./cmd/w5f
sh scripts/secret-scan.sh           # before a push: no keys or session cookies
```

For the W5F itself (the T7200 has no SSE4.2, so the amd64 level must stay at v1):

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 go build -trimpath -ldflags "-s -w" -o bin/w5f-linux-amd64 ./cmd/w5f
```

For a Mac, from any system:

```sh
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o bin/w5f-darwin-arm64 ./cmd/w5f
```

Golden files: `go test ./internal/render -update` rewrites `testdata/golden/` after an intended rendering change — review the diff.

```
cmd/w5f                    CLI entry point
cmd/w5f-release            release tool: key, cross-builds, signed manifest (developer only)

the reader
  internal/doc             document model (blocks, inline spans, links, columns)
  internal/htmlconv        HTML → document (generic rules + Wikidot profile)
  internal/render          document → terminal lines for a width (pure, tested)
  internal/theme           themes (amber, day, cold, night, green) and their contrast test
  internal/tui             Bubble Tea reader: side menu, rooms, bottom bar, keys
  internal/source          resolve targets: files, URLs, shorthands, w5f:random, Wayback fallback

getting pages
  internal/fetch           HTTP client: cache, conditional requests, politeness delay, verification walls
  internal/browser         a real browser when one is needed: opening pages, sessions from Chromium or Firefox
  internal/solver          the optional local Byparr: install, start, stop
  internal/crom            Crom GraphQL client (random pages, wiki search)
  internal/search          web search (DuckDuckGo HTML) and wiki search result pages
  internal/smallweb        Gemini (trust on first use) and Gopher clients, gemtext and gophermap conversion
  internal/reddit          Reddit via old.reddit.com with the user's own session (Redlib optional)

the rooms
  internal/feeds           periodicals: built-in catalog (catalog.toml), sync, shelf/item pages
  internal/books           book readers (EPUB, MOBI/AZW3, FB2, PDF), ~/Archive/Books, Internet Archive, Gutenberg & Standard Ebooks, progress
  internal/libgen          Library Genesis protocol, metadata, mirrors, MD5-verified downloads
  internal/sitecat         site catalogs: search discovery, result-list learning, full search, downloads
  internal/fiction         internet fiction: Royal Road, XenForo, AO3, WordPress, Reddit series, following, FanFicFare bridge
  internal/comics          comics library (CBZ, ComicInfo, progress) and the Comics pages
  internal/comics/suwayomi Suwayomi-Server client, start/stop, official install, settings
  internal/comics/view     the comics viewer (an X11 window or a browser tab, layout, spreads, RTL)
  internal/solo            the Gaming Table: oracle, dice, sparks, characters, threads, counters, log
  internal/usenet          NNTP reader, read state, kill file
  internal/discover        deep random families and your own sites, Daily Packet, almanac, tarot and I Ching, Obscure & Archived Worlds
  internal/ultan           Ultan's notes and ledger
  internal/weeding         The Weeding Room: what is kept on disk, the page cache limit, removal one thing at a time

your archive
  internal/personal        reading queue, notes, clippings, saved pages (Markdown files)
  internal/index           full-text search over everything read (SQLite FTS5, Turkish folding)
  internal/catalog         call numbers (FIC·SCP·173, PER·…, BK·GUT·…)
  internal/dict            pop-up StarDict dictionary
  internal/store           SQLite state (feeds, items, history, books, serials), pure Go

the install
  internal/config          config.toml: folders, browser, Java, cache limit
  internal/sysdeps         system programs (Java, fonts, Poppler) and how this system installs them
  internal/doctor          install checks, live source checks, render bench
  internal/update          signed self-update and rollback
  platform/antix           boot shell for the W5F laptop (kmscon or X, Terminus, Amber P3)

testdata/pages             captured pages used as fixtures
testdata/golden            expected renderings
docs/superpowers           design specs and implementation plans, one per feature
```

</details>
