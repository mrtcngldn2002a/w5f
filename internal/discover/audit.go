package discover

import "fmt"

// FamilyNames lists Deep random's own shelves, in the order they were added
// (the source audit draws from each in turn).
func FamilyNames() []string {
	var out []string
	for _, f := range families {
		out = append(out, f.Name())
	}
	return out
}

// FamilyByName is one of Deep random's own shelves; nil when there is none.
func FamilyByName(name string) Family {
	for _, f := range families {
		if f.Name() == name {
			return f
		}
	}
	return nil
}

// HallSources names every source of the Open Shelves and the address that
// draws a random page from it alone (the live test tries each).
func HallSources() map[string]string {
	out := map[string]string{}
	for _, h := range halls {
		for i, s := range h.from {
			out[h.key+"/"+s.name] = fmt.Sprintf("%s/%s/random?s=%d", hallsTarget, h.key, i)
		}
	}
	return out
}

// HallKeys are the subjects of the Open Shelves.
func HallKeys() []string {
	var out []string
	for _, h := range halls {
		out = append(out, h.key)
	}
	return out
}
