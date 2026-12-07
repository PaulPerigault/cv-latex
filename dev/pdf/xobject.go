package pdf

import "errors"

// xobject suit les XObjects de type Form, qui peuvent contenir du texte.
func (in *interpreter) xobject(args []any) error {
	if len(args) != 1 {
		return errors.New("nom manquant")
	}
	key, _ := args[0].(name)
	target := in.objects.dict(in.res["XObject"])[key]
	d := in.objects.dict(target)
	if d == nil {
		return errors.New("XObject introuvable")
	}
	if d["Subtype"] != name("Form") {
		return nil
	}
	if len(in.saved) > maxDepth {
		return errors.New("XObjects trop imbriqués")
	}
	data, err := in.objects.stream(target)
	if err != nil {
		return err
	}
	res, outer, text := in.res, in.state, in.text
	if own := in.objects.dict(d["Resources"]); own != nil {
		in.res = own
	}
	if m, ok := in.objects.resolve(d["Matrix"]).([]any); ok {
		in.state.ctm = toMatrix(m).times(in.state.ctm)
	}
	in.saved = append(in.saved, outer)
	err = in.run(data)
	in.saved = in.saved[:len(in.saved)-1]
	in.res, in.state, in.text = res, outer, text
	return err
}
