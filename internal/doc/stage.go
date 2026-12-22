package doc

import (
	"regexp"
	"strings"
)

// The plays and radio scripts of the web are paragraphs that open on a name
// ("CECILY. Uncle Jack!", "HIGGINS [rising] Here she is", "ED:" with his
// words in the next one). Stage turns them into speeches, so that they are
// set as a printed play sets them.

var (
	// reCapsLabel: a name in capitals, up to what follows it.
	reCapsLabel = regexp.MustCompile(`^(\p{Lu}[\p{Lu}0-9.'’&#/-]*(?:[ ,]{1,2}[\p{Lu}0-9&#][\p{Lu}0-9.'’&#/-]*){0,5})(?:[.:,]?\s*[—–]|[.:]|\s*\n|\s*$|\s*[\[(])`)
	// reBareLabel: a name in capitals with the words right after it ("TYLTYL And
	// Bread, where's Bread?").
	reBareLabel = regexp.MustCompile(`^(\p{Lu}[\p{Lu}'’-]+(?: \p{Lu}[\p{Lu}'’-]+){0,3})\s+[\p{L}"“‘]`)
	// reNameLabel: a name in small letters, which a full stop or a colon ends.
	reNameLabel = regexp.MustCompile(`^((?:(?:Mrs?|Dr|St|Rev|Capt|Prof|Mme|Mlle)\. )?\p{Lu}[\p{L}'’-]*(?: [\p{L}'’-]+){0,3})(?:[.:]?\s*[—–]|[.:](?:[\s\[(]|$)|\s*\n|$|\s+\()`)
	// reNoName: a heading that recurs in a book and is no one's name.
	reNoName = regexp.MustCompile(`(?i)^(act|scene|chapter|part|book|canto|prologue|epilogue|exit|exeunt|enter|curtain|notes?|the end)\b`)
	// reNote: how a speech is spoken, or to whom, and nothing more.
	reNote = regexp.MustCompile(`^[(\[][^)\]]*[)\]]\.?$`)
	// reEffect: what a radio script says is heard.
	reEffect = regexp.MustCompile(`(?i)^(sound( effects?)?|music|sfx|effects?|orchestra|biz|cue|theme|applause)$`)
)

const (
	speechesMin   = 20   // a play has at least this many speeches,
	speechShare   = 0.35 // and so large a part of its paragraphs are speeches,
	speechesMany  = 40   // or it has this many, and they are
	longShare     = 0.2  // so large a part (long speeches in many paragraphs)
	speakerSpeaks = 3    // someone with fewer is taken for a speaker only in a play, in capitals
)

// speaker reads the name a paragraph opens with, and where the speech after
// it starts (in bytes of text).
func speaker(text string) (who string, rest int, caps bool) {
	m := reCapsLabel.FindStringSubmatchIndex(text)
	if m == nil {
		m = reBareLabel.FindStringSubmatchIndex(text)
	}
	if caps = m != nil; !caps {
		if m = reNameLabel.FindStringSubmatchIndex(text); m == nil {
			return "", 0, false
		}
	}
	who = strings.TrimRight(text[m[2]:m[3]], ". ")
	if len(who) == 0 || len(who) > 40 || caps && len(who) == 1 && strings.Contains("AIO", who) {
		return "", 0, false
	}
	rest = m[3]
	return who, len(text) - len(strings.TrimLeft(text[rest:], ".:,—– \n\t\u00a0")), caps
}

// cutInline drops the first n bytes of an inline's plain text.
func cutInline(in Inline, n int) Inline {
	var out Inline
	for _, s := range in {
		size := len(s.Text)
		if s.Break {
			size = 1
		}
		if n >= size {
			n -= size
			continue
		}
		if n > 0 {
			s.Text, n = s.Text[n:], 0
		}
		out = append(out, s)
	}
	return out
}

// Stage sets a play's speeches, when the document is a play; any other is
// left as it is.
func Stage(d *Document) {
	if d == nil {
		return
	}
	paras, speeches, apart := 0, 0, 0
	says := map[string]int{}
	ReplaceBlocks(d.Blocks, func(b Block) ([]Block, bool) {
		if h, ok := b.(Heading); ok {
			if who := headName(h); who != "" {
				says[strings.ToLower(who)]++
				apart++
			}
		}
		if p, ok := b.(Paragraph); ok {
			for _, part := range parts(p.Text, func(string) bool { return true }) {
				text := part.PlainText()
				if who, rest, _ := speaker(text); who != "" {
					says[strings.ToLower(who)]++
					if rest >= len(text) { // the words are the next paragraph
						paras--
						apart++
					} else if reNote.MatchString(text[rest:]) {
						apart++
					}
				}
				paras++
			}
		}
		return nil, false
	})
	for _, n := range says {
		if n >= speakerSpeaks {
			speeches += n
		}
	}
	share := float64(speeches) / float64(max(paras, 1))
	if speeches < speechesMin || share < longShare || share < speechShare && speeches < speechesMany {
		return
	}
	delete(says, strings.ToLower(d.Title)) // the title page says it over and over
	d.Blocks = stage(d.Blocks, says, apart*2 > speeches)
}

// headName is the name a heading consists of: some plays set the speakers so.
func headName(h Heading) string {
	text := strings.TrimSpace(h.Text.PlainText())
	if who, rest, _ := speaker(text); who != "" && rest >= len(text) && !reNoName.MatchString(who) {
		return who
	}
	return ""
}

// parts are the speeches of a paragraph: some books set a whole scene as
// one, a line to a speech. opens tells the names a part may begin with.
func parts(in Inline, opens func(who string) bool) []Inline {
	in = leadless(in)
	var out []Inline
	start, line := 0, 0
	for i, s := range in {
		if !s.Break {
			continue
		}
		// The words under a name are its own, whatever they open on.
		_, rest, _ := speaker(in[line:i].PlainText())
		alone := rest > 0 && rest >= len(in[line:i].PlainText())
		line = i + 1
		if alone {
			continue
		}
		if who, _, _ := speaker(leadless(in[i+1:]).PlainText()); who != "" && opens(who) {
			out = append(out, in[start:i])
			start = i + 1
		}
	}
	out = append(out, leadless(in[start:]))
	return out
}

// stage sets the speeches of those named in says; apart tells a play whose
// names stand above the words.
func stage(bs []Block, says map[string]int, apart bool) []Block {
	var out []Block
	waiting, colon := "", false // a name whose words are the next paragraph, and whether a colon ends it
	var note Inline             // how they are spoken, from beside the name
	flush := func() {
		switch {
		case waiting == "":
		case note != nil:
			out = append(out, Speech{Who: waiting, Text: note})
		default:
			out = append(out, Paragraph{Text: Inline{{Text: waiting}}})
		}
		waiting, note = "", nil
	}
	wait := func(who, text string) {
		waiting, colon = who, strings.HasSuffix(strings.TrimSpace(text), ":")
	}
	add := func(who string, text Inline) {
		if reEffect.MatchString(who) {
			line := Inline{{Text: who + ": ", Style: Italic}}
			for _, s := range text {
				s.Style |= Italic
				line = append(line, s)
			}
			out = append(out, Paragraph{Text: line})
			return
		}
		out = append(out, Speech{Who: who, Text: text})
	}
	for _, b := range bs {
		p, ok := b.(Paragraph)
		if !ok {
			flush()
			if h, ok := b.(Heading); ok {
				if who := headName(h); who != "" && says[strings.ToLower(who)] >= speakerSpeaks {
					wait(who, h.Text.PlainText())
					continue
				}
			}
			switch x := b.(type) {
			case Quote:
				x.Blocks = stage(x.Blocks, says, apart)
				b = x
			case Collapsible:
				x.Blocks = stage(x.Blocks, says, apart)
				b = x
			}
			out = append(out, b)
			continue
		}
		split := parts(p.Text, func(who string) bool { return says[strings.ToLower(who)] >= speakerSpeaks })
		for _, in := range split {
			text := in.PlainText()
			who, rest, caps := speaker(text)
			alone := rest >= len(text)
			known := who != "" && says[strings.ToLower(who)] >= speakerSpeaks
			// Under a name are its words, whatever they open on, but for
			// another name written as that one is.
			if waiting != "" {
				end := strings.TrimSpace(text)
				other := alone && known && !reEffect.MatchString(waiting)
				if colon {
					other = alone && who != "" && strings.HasSuffix(end, ":")
				} else if other {
					other = !strings.ContainsAny(end[len(end)-1:], ".!?")
				}
				if !other {
					if note != nil {
						in = append(append(note, Span{Text: " "}), in...)
					}
					add(waiting, in)
					waiting, note = "", nil
					continue
				}
			}
			flush()
			switch {
			case who == "" || !known && (!caps || alone):
				if len(split) == 1 {
					out = append(out, b)
				} else {
					out = append(out, Paragraph{Text: in})
				}
			case alone:
				wait(who, text)
			case apart && reNote.MatchString(text[rest:]):
				wait(who, text)
				note = cutInline(in, rest)
			default:
				add(who, cutInline(in, rest))
			}
		}
	}
	flush()
	return out
}

// leadless drops the white space and zero-width marks a paragraph opens with.
func leadless(in Inline) Inline {
	for len(in) > 0 {
		t := strings.TrimLeft(in[0].Text, " \t\n\u00a0\u200b\ufeff")
		if !in[0].Break && t != "" {
			if t == in[0].Text {
				return in
			}
			first := in[0]
			first.Text = t
			return append(Inline{first}, in[1:]...)
		}
		in = in[1:]
	}
	return in
}
