package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
)

type (
	name    string
	keyword string
	ref     int
	dict    map[name]any
)

const delimiters = "()<>[]{}/%"

var errEnd = errors.New("fin des données")

type lexer struct {
	data []byte
	pos  int
}

func isSpace(c byte) bool { return bytes.IndexByte([]byte{0, '\t', '\n', '\f', '\r', ' '}, c) >= 0 }

func (l *lexer) skipSpace() {
	for l.pos < len(l.data) {
		switch c := l.data[l.pos]; {
		case isSpace(c):
			l.pos++
		case c == '%':
			for l.pos < len(l.data) && l.data[l.pos] != '\n' && l.data[l.pos] != '\r' {
				l.pos++
			}
		default:
			return
		}
	}
}

func (l *lexer) word() string {
	start := l.pos
	for l.pos < len(l.data) && !isSpace(l.data[l.pos]) && bytes.IndexByte([]byte(delimiters), l.data[l.pos]) < 0 {
		l.pos++
	}
	return string(l.data[start:l.pos])
}

// next renvoie la valeur ou l'opérateur suivant. Les chaînes sont des []byte.
func (l *lexer) next() (any, error) {
	l.skipSpace()
	if l.pos >= len(l.data) {
		return nil, errEnd
	}
	rest := l.data[l.pos:]
	switch {
	case bytes.HasPrefix(rest, []byte("<<")):
		l.pos += 2
		return l.dictionary()
	case rest[0] == '<':
		return l.hexString()
	case rest[0] == '(':
		return l.literalString()
	case rest[0] == '[':
		l.pos++
		return l.until("]")
	case rest[0] == '/':
		l.pos++
		return name(l.word()), nil
	case bytes.HasPrefix(rest, []byte(">>")):
		l.pos += 2
		return keyword(">>"), nil
	case bytes.IndexByte([]byte(delimiters), rest[0]) >= 0:
		l.pos++
		return keyword(rest[:1]), nil
	}
	w := l.word()
	if n, err := strconv.ParseFloat(w, 64); err == nil {
		return n, nil
	}
	return keyword(w), nil
}

// until lit les valeurs jusqu'au jeton fermant et réduit "n g R" en référence.
func (l *lexer) until(end keyword) ([]any, error) {
	var values []any
	for {
		v, err := l.next()
		if err != nil {
			return nil, fmt.Errorf("%q manquant : %w", end, err)
		}
		switch {
		case v == end:
			return values, nil
		case v == keyword("R") && len(values) >= 2:
			n, ok := values[len(values)-2].(float64)
			if !ok {
				return nil, errors.New("référence invalide")
			}
			values = append(values[:len(values)-2], ref(n))
		default:
			values = append(values, v)
		}
	}
}

func (l *lexer) dictionary() (dict, error) {
	values, err := l.until(">>")
	if err != nil {
		return nil, err
	}
	d := dict{}
	for i := 0; i+1 < len(values); i += 2 {
		key, ok := values[i].(name)
		if !ok {
			return nil, errors.New("clé de dictionnaire invalide")
		}
		d[key] = values[i+1]
	}
	return d, nil
}
