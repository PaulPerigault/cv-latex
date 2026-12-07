package pdf

import (
	"errors"
	"unicode/utf16"
)

// cmap associe les codes de caractère sur un octet à leur texte Unicode.
type cmap map[byte]string

func decodeUTF16(b []byte, offset int) string {
	units := make([]uint16, len(b)/2)
	for i := range units {
		units[i] = uint16(b[2*i])<<8 | uint16(b[2*i+1])
	}
	if len(units) > 0 {
		units[len(units)-1] += uint16(offset)
	}
	return string(utf16.Decode(units))
}

func parseCMap(data []byte) (cmap, error) {
	m := cmap{}
	l := &lexer{data: data}
	var pending []any
	for {
		v, err := l.next()
		if errors.Is(err, errEnd) {
			return m, nil
		}
		if err != nil {
			return nil, err
		}
		switch v {
		case keyword("beginbfchar"), keyword("beginbfrange"):
			pending = nil
		case keyword("endbfchar"):
			for i := 0; i+1 < len(pending); i += 2 {
				m.add(pending[i], pending[i], pending[i+1])
			}
		case keyword("endbfrange"):
			for i := 0; i+2 < len(pending); i += 3 {
				m.add(pending[i], pending[i+1], pending[i+2])
			}
		default:
			pending = append(pending, v)
		}
	}
}

func (m cmap) add(low, high, target any) {
	lo, okLow := low.([]byte)
	hi, okHigh := high.([]byte)
	if !okLow || !okHigh || len(lo) != 1 || len(hi) != 1 {
		return
	}
	for code := int(lo[0]); code <= int(hi[0]); code++ {
		offset := code - int(lo[0])
		switch t := target.(type) {
		case []byte:
			m[byte(code)] = decodeUTF16(t, offset)
		case []any:
			if offset < len(t) {
				if s, ok := t[offset].([]byte); ok {
					m[byte(code)] = decodeUTF16(s, 0)
				}
			}
		}
	}
}
