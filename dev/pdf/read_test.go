package pdf

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"math"
	"strings"
	"testing"
)

const testCMap = `/CIDInit /ProcSet findresource begin
begincmap
1 begincodespacerange <00> <FF> endcodespacerange
1 beginbfrange <20> <7E> <0020> endbfrange
2 beginbfchar <15> <2014> <E9> <00E9> endbfchar
endcmap end`

func stream(dict, body string, compress bool) string {
	if compress {
		var b bytes.Buffer
		w := zlib.NewWriter(&b)
		w.Write([]byte(body))
		w.Close()
		body, dict = b.String(), dict+" /Filter /FlateDecode"
	}
	return fmt.Sprintf("<< %s /Length %d >>\nstream\n%s\nendstream", dict, len(body), body)
}

func file(objects map[int]string) []byte {
	var b strings.Builder
	b.WriteString("%PDF-1.5\n")
	for n := 1; n <= 20; n++ {
		if body, ok := objects[n]; ok {
			fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", n, body)
		}
	}
	return []byte(b.String())
}

// onePage renvoie les objets d'un document d'une page qui affiche content.
func onePage(content string, compress bool) map[int]string {
	return map[int]string{
		1: "<< /Type /Catalog /Pages 2 0 R >>",
		2: "<< /Type /Pages /Kids [3 0 R] /Count 1 /Resources << /Font << /F1 5 0 R >> >> >>",
		3: "<< /Type /Page /Parent 2 0 R /Contents 4 0 R >>",
		4: stream("", content, compress),
		5: "<< /Type /Font /Subtype /Type1 /ToUnicode 6 0 R >>",
		6: stream("", testCMap, compress),
	}
}

func TestReadRuns(t *testing.T) {
	tests := []struct {
		name    string
		content string
		text    string
		size    float64
	}{
		{"plain", "BT /F1 9.9626 Tf 10 10 Td (Dev)Tj ET", "Dev", 9.9626},
		{"kerned array keeps word", "BT /F1 10 Tf [(De)-20(v)]TJ ET", "Dev", 10},
		{"wide gap is a space", "BT /F1 10 Tf [(a)-333(b)]TJ ET", "a b", 10},
		{"bfchar and octal escape", `BT /F1 10 Tf (\025\351)Tj ET`, "\u2014é", 10},
		{"hex string", "BT /F1 10 Tf <4F6B>Tj ET", "Ok", 10},
		{"text matrix scales size", "BT /F1 10 Tf 1 0 0 0.5 0 0 Tm (x)Tj ET", "x", 5},
		{"horizontal expansion keeps size", "BT /F1 10 Tf 1.02 0 0 1 0 0 Tm (x)Tj ET", "x", 10},
		{"graphics state scales size", "q 0.8 0 0 0.8 0 0 cm BT /F1 10 Tf (x)Tj ET Q", "x", 8},
		{"restore cancels scale", "q 0.8 0 0 0.8 0 0 cm Q BT /F1 10 Tf (x)Tj ET", "x", 10},
		{"move separates words", "BT /F1 10 Tf (a)Tj 0 -12 Td (b)Tj ET", "a b", 10},
	}
	for _, tt := range tests {
		for _, compress := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/compress=%v", tt.name, compress), func(t *testing.T) {
				doc, err := Read(file(onePage(tt.content, compress)))
				if err != nil {
					t.Fatal(err)
				}
				if len(doc.Pages) != 1 {
					t.Fatalf("pages = %d, want 1", len(doc.Pages))
				}
				if got := doc.Pages[0].Text(); got != tt.text {
					t.Errorf("text = %q, want %q", got, tt.text)
				}
				for _, r := range doc.Pages[0] {
					if math.Abs(r.Size-tt.size) > 0.001 {
						t.Errorf("size = %v, want %v", r.Size, tt.size)
					}
				}
			})
		}
	}
}

func TestReadStructure(t *testing.T) {
	twoPages := onePage("BT /F1 10 Tf (a)Tj ET", false)
	twoPages[2] = "<< /Type /Pages /Kids [3 0 R 7 0 R] /Count 2 /Resources << /Font << /F1 5 0 R >> >> >>"
	twoPages[7] = "<< /Type /Page /Parent 2 0 R /Contents [4 0 R] >>"

	packed := onePage("BT /F1 10 Tf (a)Tj ET", true)
	first, second := packed[1], packed[3]
	header := fmt.Sprintf("1 0 3 %d ", len(first)+1)
	packed[8] = stream(fmt.Sprintf("/Type /ObjStm /N 2 /First %d", len(header)), header+first+" "+second, true)
	delete(packed, 1)
	delete(packed, 3)

	form := onePage("/Fm1 Do", false)
	form[3] = "<< /Type /Page /Contents 4 0 R /Resources << /XObject << /Fm1 7 0 R >> >> >>"
	form[7] = stream("/Subtype /Form /Matrix [0.5 0 0 0.5 0 0] /Resources << /Font << /F1 5 0 R >> >>",
		"BT /F1 10 Tf (a)Tj ET", false)

	tests := []struct {
		name  string
		data  []byte
		pages int
		size  float64
	}{
		{"two pages", file(twoPages), 2, 10},
		{"object stream", file(packed), 1, 10},
		{"form xobject", file(form), 1, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc, err := Read(tt.data)
			if err != nil {
				t.Fatal(err)
			}
			if len(doc.Pages) != tt.pages {
				t.Fatalf("pages = %d, want %d", len(doc.Pages), tt.pages)
			}
			if len(doc.Pages[0]) != 1 || doc.Pages[0][0].Size != tt.size {
				t.Errorf("runs = %+v, want one run of size %v", doc.Pages[0], tt.size)
			}
		})
	}
}

func TestReadRefusesWhatItCannotMeasure(t *testing.T) {
	noMap := onePage("BT /F1 10 Tf (a)Tj ET", false)
	noMap[5] = "<< /Type /Font /Subtype /Type1 >>"
	badFilter := onePage("", false)
	badFilter[4] = "<< /Filter /LZWDecode /Length 1 >>\nstream\nx\nendstream"

	tests := []struct {
		name string
		data []byte
	}{
		{"not a pdf", []byte("hello")},
		{"no page", file(map[int]string{1: "<< /Type /Catalog /Pages 2 0 R >>", 2: "<< /Type /Pages /Kids [] >>"})},
		{"font without ToUnicode", file(noMap)},
		{"unmapped character", file(onePage(`BT /F1 10 Tf (\001)Tj ET`, false))},
		{"unknown font", file(onePage("BT /F9 10 Tf (a)Tj ET", false))},
		{"unknown filter", file(badFilter)},
		{"inline image", file(onePage("BI /W 1 ID x EI", false))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Read(tt.data); err == nil {
				t.Error("want an error")
			}
		})
	}
}
