package doc

import (
	"strings"
	"testing"
)

func lines(s string) Paragraph {
	var in Inline
	for i, l := range strings.Split(s, "\n") {
		if i > 0 {
			in = append(in, Span{Break: true})
		}
		in = append(in, Span{Text: l})
	}
	return Paragraph{Text: in}
}

func TestSpeaker(t *testing.T) {
	for _, c := range []struct{ text, who, rest string }{
		{"CECILY.\nUncle Jack!", "CECILY", "Uncle Jack!"},
		{"HIGGINS [rising hastily] Here she is", "HIGGINS", "[rising hastily] Here she is"},
		{"THE PARLOR-MAID [opening the door] Miss Doolittle.", "THE PARLOR-MAID", "[opening the door] Miss Doolittle."},
		{"CHRIS—[Hurt—pleadingly.] You", "CHRIS", "[Hurt—pleadingly.] You"},
		{"BURKE—I'm telling you", "BURKE", "I'm telling you"},
		{"SOCRATES: Then let us begin", "SOCRATES", "Then let us begin"},
		{"Mrs. Popov. (Gazing) You shall see", "Mrs. Popov", "(Gazing) You shall see"},
		{"Luka. Yes, ma'am.", "Luka", "Yes, ma'am."},
		{"MRS. HIGGINS [warningly] Or of manners?", "MRS. HIGGINS", "[warningly] Or of manners?"},
		{"ED:", "ED", ""},
		{"TYLTYL And Bread, where's Bread?", "TYLTYL", "And Bread, where's Bread?"},
		{"THE LIME-TREE I do not remember", "THE LIME-TREE", "I do not remember"},
		{"Kyral.—Do you now", "Kyral", "Do you now"},
		{"I (said he) went", "", ""},
		{"The day was long and nobody came.", "", ""},
	} {
		who, rest, _ := speaker(c.text)
		if who != c.who || who != "" && c.text[rest:] != c.rest {
			t.Errorf("%q: %q, %q", c.text, who, c.text[rest:])
		}
	}
}

func TestStage(t *testing.T) {
	d := &Document{Blocks: []Block{Heading{Level: 2, Text: Inline{{Text: "ACT I"}}}, lines("(A room.)")}}
	for range 10 {
		d.Blocks = append(d.Blocks, lines("Luka. Yes."), lines("SMIRNOV:"), lines("You are an ass!"))
	}
	d.Blocks = append(d.Blocks, lines("SOUND:"), lines("DOOR"), lines("SOUND:"), lines("DOOR"), lines("SOUND:"), lines("DOOR SLAMS"), lines("COOK. Soup!"))
	Stage(d)
	if s, ok := d.Blocks[2].(Speech); !ok || s.Who != "Luka" || s.Text.PlainText() != "Yes." {
		t.Errorf("the first speech: %#v", d.Blocks[2])
	}
	if s, ok := d.Blocks[3].(Speech); !ok || s.Who != "SMIRNOV" || s.Text.PlainText() != "You are an ass!" {
		t.Errorf("a name above its words: %#v", d.Blocks[3])
	}
	n := len(d.Blocks)
	if p, ok := d.Blocks[n-2].(Paragraph); !ok || p.Text.PlainText() != "SOUND: DOOR SLAMS" {
		t.Errorf("a sound: %#v", d.Blocks[n-2])
	}
	if s, ok := d.Blocks[n-1].(Speech); !ok || s.Who != "COOK" {
		t.Errorf("a part of one line: %#v", d.Blocks[n-1])
	}

	// A scene in one paragraph, and words under a name that read like a name.
	d = &Document{}
	for range 7 {
		d.Blocks = append(d.Blocks, lines("Glo. How?\nYorke. Little\nas I am\nGlo. Good"), lines("AL:"), lines("Good. Sit."), lines("Good. So."))
	}
	Stage(d)
	var got []string
	for _, b := range d.Blocks[:5] {
		if s, ok := b.(Speech); ok {
			got = append(got, s.Who+"|"+s.Text.PlainText())
		}
	}
	if strings.Join(got[:4], " ; ") != "Glo|How? ; Yorke|Little\nas I am ; Glo|Good ; AL|Good. Sit." {
		t.Errorf("a scene in one paragraph: %q", got)
	}

	// Names above the words, and how they are spoken beside the name; names
	// as headings.
	d = &Document{}
	for range 11 {
		d.Blocks = append(d.Blocks, lines("Martha (affrighted, looking about)"), lines("I have seen him!"), lines("Nicodemus"), lines("Where is he?"), lines("(They wait.)"))
	}
	Stage(d)
	if s, ok := d.Blocks[0].(Speech); !ok || s.Who != "Martha" || s.Text.PlainText() != "(affrighted, looking about) I have seen him!" {
		t.Errorf("a note beside the name: %#v", d.Blocks[0])
	}
	if s, ok := d.Blocks[1].(Speech); !ok || s.Who != "Nicodemus" || len(d.Blocks) != 33 {
		t.Errorf("%d blocks, the second %#v", len(d.Blocks), d.Blocks[1])
	}
	d = &Document{}
	for range 11 {
		d.Blocks = append(d.Blocks, Heading{Level: 5, Text: Inline{{Text: "ODYSSEUS"}}}, lines("And none?"), Heading{Level: 5, Text: Inline{{Text: "SCENE II"}}}, Heading{Level: 5, Text: Inline{{Text: "CHORUS"}}}, lines("None."))
	}
	Stage(d)
	if s, ok := d.Blocks[0].(Speech); !ok || s.Who != "ODYSSEUS" {
		t.Errorf("a name as a heading: %#v", d.Blocks[0])
	}
	if _, ok := d.Blocks[1].(Heading); !ok {
		t.Errorf("a scene's heading: %#v", d.Blocks[1])
	}

	prose := &Document{}
	for i := range 40 {
		prose.Blocks = append(prose.Blocks, lines(string(rune('A'+i%26))+strings.Repeat("o", i)+" went out. The rain had stopped."), lines("Nobody spoke for a while."), lines("It was late, and nobody came."))
		if i%4 == 0 {
			prose.Blocks = append(prose.Blocks, lines("London. A wet evening."))
		}
	}
	Stage(prose)
	for _, b := range prose.Blocks {
		if _, ok := b.(Speech); ok {
			t.Fatal("a story was staged")
		}
	}
}
