package convert

import "strings"

// Wrap hard-wraps prose at a column width: words greedy-fill lines up to the
// width, words wider than the width keep their own lines whole, existing
// line breaks stay. It is a pure (string, int) -> string function.
func Wrap(text string, columns int) string {
	if columns <= 0 || len(text) <= columns {
		return text
	}
	var out strings.Builder
	for i, line := range strings.Split(text, "\n") {
		if i > 0 {
			out.WriteString("\n")
		}
		if len(line) <= columns {
			out.WriteString(line)
			continue
		}
		out.WriteString(wrapLine(line, columns))
	}
	return out.String()
}

func wrapLine(line string, columns int) string {
	words := strings.Fields(line)
	var out strings.Builder
	var current strings.Builder
	wrote := false
	for _, word := range words {
		if len(word) > columns {
			if current.Len() > 0 {
				if wrote {
					out.WriteString("\n")
				}
				out.WriteString(current.String())
				wrote = true
				current.Reset()
			}
			if wrote {
				out.WriteString("\n")
			}
			out.WriteString(word)
			wrote = true
			continue
		}
		switch {
		case current.Len() == 0:
			current.WriteString(word)
		case current.Len()+1+len(word) <= columns:
			current.WriteString(" " + word)
		default:
			if wrote {
				out.WriteString("\n")
			}
			out.WriteString(current.String())
			wrote = true
			current.Reset()
			current.WriteString(word)
		}
	}
	if current.Len() > 0 {
		if wrote {
			out.WriteString("\n")
		}
		out.WriteString(current.String())
	}
	return out.String()
}
