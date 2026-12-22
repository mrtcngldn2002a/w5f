package render

import (
	"testing"

	"w5f/internal/doc"
)

func TestSpeech(t *testing.T) {
	say := func(who, text string, film bool) doc.Speech {
		return doc.Speech{Who: who, Text: doc.Inline{{Text: text}}, Film: film}
	}
	d := &doc.Document{Blocks: []doc.Block{
		say("JACK", "Your aunt! That is all very well, but why?", false), say("Mrs. Popov", "Yes.", false),
		say("DUDE", "Nobody calls me that, man. You got the wrong guy.", true),
	}}
	want := "JACK. Your aunt! That is all very well, but why?\nMrs. Popov. Yes.\n\n                DUDE\n        Nobody calls me that, man. You got\n        the wrong guy.\n"
	if got := text(Render(d, Options{Width: 50})); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if got := text(Render(d, Options{Width: 24})); got != "JACK. Your aunt! That is\n    all very well, but\n    why?\nMrs. Popov. Yes.\n\nDUDE\nNobody calls me that,\nman. You got the wrong\nguy.\n" {
		t.Errorf("narrow:\n%s", got)
	}
}
