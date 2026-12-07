package pdf

import (
	"bytes"
	"encoding/hex"
	"errors"
)

func (l *lexer) hexString() ([]byte, error) {
	end := bytes.IndexByte(l.data[l.pos:], '>')
	if end < 0 {
		return nil, errors.New("chaîne hexadécimale non fermée")
	}
	digits := bytes.Join(bytes.Fields(l.data[l.pos+1:l.pos+end]), nil)
	l.pos += end + 1
	if len(digits)%2 == 1 {
		digits = append(digits, '0')
	}
	return hex.DecodeString(string(digits))
}

func (l *lexer) literalString() ([]byte, error) {
	var out []byte
	depth := 0
	for l.pos++; l.pos < len(l.data); l.pos++ {
		c := l.data[l.pos]
		switch {
		case c == '\\' && l.pos+1 < len(l.data):
			l.pos++
			out = l.escape(out)
			continue
		case c == '(':
			depth++
		case c == ')' && depth == 0:
			l.pos++
			return out, nil
		case c == ')':
			depth--
		}
		out = append(out, c)
	}
	return nil, errors.New("chaîne non fermée")
}

// escape décode la séquence qui suit une barre oblique inverse, à l.pos.
func (l *lexer) escape(out []byte) []byte {
	c := l.data[l.pos]
	if i := bytes.IndexByte([]byte("nrtbf"), c); i >= 0 {
		return append(out, "\n\r\t\b\f"[i])
	}
	if c == '\n' || c == '\r' {
		return out
	}
	if c < '0' || c > '7' {
		return append(out, c)
	}
	value := 0
	for n := 0; n < 3 && l.pos < len(l.data) && l.data[l.pos] >= '0' && l.data[l.pos] <= '7'; n++ {
		value = value*8 + int(l.data[l.pos]-'0')
		l.pos++
	}
	l.pos--
	return append(out, byte(value))
}
