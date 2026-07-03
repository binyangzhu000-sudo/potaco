package cli

import (
	"strings"
	"unicode/utf8"
)

func safeTerminalText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == '\x1b':
			i = skipANSI(s, i+size)
		case r == '\x9b':
			i = skipCSI(s, i+size)
		case r == '\n' || r == '\r' || r == '\t':
			b.WriteByte(' ')
			i += size
		case r < 0x20 || (r >= 0x7f && r <= 0x9f):
			i += size
		default:
			b.WriteRune(r)
			i += size
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func skipANSI(s string, i int) int {
	if i >= len(s) {
		return i
	}
	switch s[i] {
	case '[':
		return skipCSI(s, i+1)
	case ']':
		return skipOSC(s, i+1)
	default:
		_, size := utf8.DecodeRuneInString(s[i:])
		return i + size
	}
}

func skipCSI(s string, i int) int {
	for i < len(s) {
		c := s[i]
		i++
		if c >= 0x40 && c <= 0x7e {
			return i
		}
	}
	return i
}

func skipOSC(s string, i int) int {
	for i < len(s) {
		if s[i] == '\a' {
			return i + 1
		}
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '\\' {
			return i + 2
		}
		i++
	}
	return i
}
