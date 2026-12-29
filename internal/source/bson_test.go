package source_test

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/geovla93/mongolens/internal/source"
	"go.mongodb.org/mongo-driver/v2/bson"
)

const ordersFile = "testdata/orders.bson"

// A document with no fields, used where the content does not matter.
const emptyDoc = "\x05\x00\x00\x00\x00"

func readAll(data []byte) ([]bson.Raw, error) {
	var docs []bson.Raw
	for doc, err := range source.ReadBSONFile(bytes.NewReader(data)) {
		if err != nil {
			return docs, err
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

func readFixture(t testing.TB) []byte {
	t.Helper()
	data, err := os.ReadFile(ordersFile)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestReadBSONFileReturnsEveryDocument(t *testing.T) {
	// The output of bsondump for the same file.
	want := []string{
		`{"_id":{"$oid":"65a000000000000000000001"},"placedAt":{"$date":{"$numberLong":"1705311000000"}},"total":{"$numberDecimal":"19.99"},"items":[{"sku":"MUG-1","sizes":[{"$numberInt":"1"},{"$numberInt":"2"}]},{"sku":"PEN-7","sizes":[]}]}`,
		`{"_id":{"$oid":"65a000000000000000000002"},"placedAt":{"$date":{"$numberLong":"1706745600000"}},"total":{"$numberDecimal":"5.00"},"items":[]}`,
		`{"_id":{"$oid":"65a000000000000000000003"},"placedAt":null,"total":{"$numberDecimal":"120.50"},"items":[{"sku":"BAG-3","sizes":[{"$numberInt":"40"}]}]}`,
	}

	docs, err := readAll(readFixture(t))
	if err != nil {
		t.Fatal(err)
	}

	var got []string
	for _, doc := range docs {
		json, err := bson.MarshalExtJSON(doc, true, false)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, string(json))
	}
	if !slices.Equal(got, want) {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestReadBSONFileEmptyFile(t *testing.T) {
	docs, err := readAll(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 0 {
		t.Errorf("got %d documents, want none", len(docs))
	}
}

func TestReadBSONFileBadInput(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr string
	}{
		{"length under 5 bytes", "\x04\x00\x00\x00", "invalid BSON length 4"},
		{"negative length", "\xff\xff\xff\xff", "invalid BSON length -1"},
		{"length over 16 MiB", "\x01\x00\x00\x01", "invalid BSON length 16777217"},
		{"cut off in the length", "\x05\x00", "unexpected EOF"},
		{"cut off after the length", "\x05\x00\x00\x00", "unexpected EOF"},
		{"cut off in the body", "\x08\x00\x00\x00\x0aa", "unexpected EOF"},
		{"no terminator", "\x05\x00\x00\x00\x01", "corrupt"},
		{"string longer than its document", "\x0d\x00\x00\x00\x02a\x00\xff\x00\x00\x00x\x00", "corrupt"},
		{"unknown type", "\x08\x00\x00\x00\x20a\x00\x00", "corrupt"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// A good document goes first, so the error must name document 2.
			docs, err := readAll([]byte(emptyDoc + tt.input))
			if err == nil {
				t.Fatal("got no error")
			}
			if !strings.Contains(err.Error(), "document 2") || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got error %q, want it to mention document 2 and %q", err, tt.wantErr)
			}
			if len(docs) != 1 {
				t.Errorf("got %d documents before the error, want 1", len(docs))
			}
		})
	}
}

func FuzzReadBSONFile(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte(emptyDoc))
	f.Add(readFixture(f))

	f.Fuzz(func(t *testing.T, data []byte) {
		docs, err := readAll(data)

		var joined []byte
		for _, doc := range docs {
			joined = append(joined, doc...)
		}
		if !bytes.HasPrefix(data, joined) {
			t.Error("documents differ from the bytes that were read")
		}
		if err == nil && len(joined) != len(data) {
			t.Errorf("read %d of %d bytes without an error", len(joined), len(data))
		}
	})
}
