package pdf

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// wordGap : ajustement TJ, en millièmes de cadratin, lu comme une espace.
const wordGap = -150

// matrix garde la partie linéaire d'une transformation PDF : les translations
// ne changent jamais la taille d'un glyphe.
type matrix [4]float64

var identity = matrix{1, 0, 0, 1}

func (m matrix) times(n matrix) matrix {
	return matrix{
		m[0]*n[0] + m[1]*n[2], m[0]*n[1] + m[1]*n[3],
		m[2]*n[0] + m[3]*n[2], m[2]*n[1] + m[3]*n[3],
	}
}

type state struct {
	ctm  matrix
	font name
	size float64
}

type interpreter struct {
	objects objects
	res     dict
	state   state
	saved   []state
	text    matrix
	moved   bool
	runs    Page
}

func (in *interpreter) run(content []byte) error {
	l := &lexer{data: content}
	var args []any
	for {
		v, err := l.next()
		if errors.Is(err, errEnd) {
			return nil
		}
		if err != nil {
			return err
		}
		op, ok := v.(keyword)
		if !ok {
			args = append(args, v)
			continue
		}
		if err := in.apply(op, args); err != nil {
			return fmt.Errorf("opérateur %s : %w", op, err)
		}
		args = args[:0]
	}
}

func (in *interpreter) apply(op keyword, args []any) error {
	switch op {
	case "q":
		in.saved = append(in.saved, in.state)
	case "Q":
		if n := len(in.saved); n > 0 {
			in.state, in.saved = in.saved[n-1], in.saved[:n-1]
		}
	case "cm":
		in.state.ctm = toMatrix(args).times(in.state.ctm)
	case "BT":
		in.text, in.moved = identity, true
	case "Tm":
		in.text, in.moved = toMatrix(args), true
	case "Td", "TD", "T*":
		in.moved = true
	case "Tf":
		if len(args) == 2 {
			in.state.font, _ = args[0].(name)
			in.state.size, _ = args[1].(float64)
		}
	case "Tj", "TJ", "'", `"`:
		if len(args) == 0 {
			return errors.New("texte manquant")
		}
		in.moved = in.moved || op == "'" || op == `"`
		return in.show(args[len(args)-1])
	case "Do":
		return in.xobject(args)
	case "BI":
		return errors.New("image en ligne non gérée")
	}
	return nil
}

func toMatrix(args []any) matrix {
	m := identity
	for i := 0; i < len(m) && i < len(args); i++ {
		m[i], _ = args[i].(float64)
	}
	return m
}

func (in *interpreter) show(operand any) error {
	font := in.objects.dict(in.objects.dict(in.res["Font"])[in.state.font])
	if font == nil || font["Subtype"] == name("Type0") {
		return fmt.Errorf("police %s absente ou non gérée", in.state.font)
	}
	data, err := in.objects.stream(font["ToUnicode"])
	if err != nil {
		return fmt.Errorf("police %s sans table ToUnicode : %w", in.state.font, err)
	}
	codes, err := parseCMap(data)
	if err != nil {
		return err
	}
	parts, ok := operand.([]any)
	if !ok {
		parts = []any{operand}
	}
	var text strings.Builder
	for _, part := range parts {
		switch p := part.(type) {
		case float64:
			if p < wordGap {
				text.WriteByte(' ')
			}
		case []byte:
			for _, c := range p {
				s, known := codes[c]
				if !known {
					return fmt.Errorf("police %s : caractère %d sans Unicode", in.state.font, c)
				}
				text.WriteString(s)
			}
		}
	}
	in.add(text.String())
	return nil
}

func (in *interpreter) add(text string) {
	m := in.text.times(in.state.ctm)
	if in.moved && len(in.runs) > 0 {
		text = " " + text
	}
	in.moved = false
	in.runs = append(in.runs, Run{Size: in.state.size * math.Hypot(m[2], m[3]), Text: text})
}
