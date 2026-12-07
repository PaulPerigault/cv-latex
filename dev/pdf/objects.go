package pdf

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"regexp"
)

type object struct {
	value any
	raw   []byte // contenu du flux, encore encodé
}

type objects map[ref]object

var header = regexp.MustCompile(`(\d+)\s+\d+\s+obj\b`)

// load lit les objets dans l'ordre du fichier, puis ceux des flux d'objets.
// Une définition plus tardive remplace la précédente (mises à jour incrémentales).
func load(data []byte) (objects, error) {
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		return nil, errors.New("ce n'est pas un PDF")
	}
	all := objects{}
	var packs []ref
	for pos := 0; ; {
		m := header.FindSubmatchIndex(data[pos:])
		if m == nil {
			break
		}
		var id ref
		fmt.Sscan(string(data[pos+m[2]:pos+m[3]]), &id)
		l := &lexer{data: data, pos: pos + m[1]}
		value, err := l.next()
		if err != nil {
			return nil, fmt.Errorf("objet %d : %w", id, err)
		}
		obj := object{value: value}
		if d, ok := value.(dict); ok {
			obj.raw = l.streamBody(d)
			if d["Type"] == name("ObjStm") {
				packs = append(packs, id)
			}
		}
		all[id], pos = obj, l.pos
	}
	for _, id := range packs {
		if err := all.unpack(id); err != nil {
			return nil, fmt.Errorf("flux d'objets %d : %w", id, err)
		}
	}
	return all, nil
}

func (l *lexer) streamBody(d dict) []byte {
	l.skipSpace()
	if !bytes.HasPrefix(l.data[l.pos:], []byte("stream")) {
		return nil
	}
	l.pos += len("stream")
	if l.pos < len(l.data) && l.data[l.pos] == '\r' {
		l.pos++
	}
	if l.pos < len(l.data) && l.data[l.pos] == '\n' {
		l.pos++
	}
	start := l.pos
	length, ok := d["Length"].(float64)
	if !ok || start+int(length) > len(l.data) {
		length = float64(max(bytes.Index(l.data[start:], []byte("endstream")), 0))
	}
	l.pos = start + int(length)
	return l.data[start:l.pos]
}

func (o objects) resolve(v any) any {
	if id, ok := v.(ref); ok {
		return o[id].value
	}
	return v
}

func (o objects) dict(v any) dict {
	d, _ := o.resolve(v).(dict)
	return d
}

// stream renvoie le contenu décodé d'un flux référencé.
func (o objects) stream(v any) ([]byte, error) {
	id, ok := v.(ref)
	if !ok || o[id].raw == nil {
		return nil, errors.New("flux introuvable")
	}
	filter := o.resolve(o.dict(v)["Filter"])
	if list, ok := filter.([]any); ok && len(list) == 1 {
		filter = list[0]
	}
	switch filter {
	case nil:
		return o[id].raw, nil
	case name("FlateDecode"):
		r, err := zlib.NewReader(bytes.NewReader(o[id].raw))
		if err != nil {
			return nil, err
		}
		return io.ReadAll(r)
	}
	return nil, fmt.Errorf("filtre non géré : %v", filter)
}

func (o objects) unpack(id ref) error {
	body, err := o.stream(id)
	if err != nil {
		return err
	}
	d := o.dict(id)
	count, _ := d["N"].(float64)
	first, _ := d["First"].(float64)
	index := &lexer{data: body}
	for range int(count) {
		num, errNum := index.next()
		offset, errOffset := index.next()
		n, okNum := num.(float64)
		off, okOffset := offset.(float64)
		if errNum != nil || errOffset != nil || !okNum || !okOffset || int(first+off) > len(body) {
			return errors.New("index invalide")
		}
		l := &lexer{data: body, pos: int(first + off)}
		// pdfTeX ne range dans ces flux que des dictionnaires et des tableaux.
		value, err := l.next()
		if err != nil {
			return err
		}
		o[ref(n)] = object{value: value}
	}
	return nil
}
