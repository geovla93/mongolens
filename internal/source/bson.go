package source

import (
	"encoding/binary"
	"fmt"
	"io"
	"iter"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const maxDocumentSize = 16 << 20 // 16 MiB

// ReadBSONFile returns the documents in r, which holds BSON documents back to
// back. It stops at the first error. The sequence can only be ranged over once,
// because it consumes r.
//
// Only the top level of each document is checked. The contents of strings,
// arrays and embedded documents may still be corrupt, so handle errors when
// walking into them. RawValue methods such as StringValue can panic.
func ReadBSONFile(r io.Reader) iter.Seq2[bson.Raw, error] {
	return func(yield func(bson.Raw, error) bool) {
		var header [4]byte

		for i := 1; ; i++ {
			_, err := io.ReadFull(r, header[:])
			if err == io.EOF {
				return
			}
			if err != nil {
				yield(nil, fmt.Errorf("document %d length: %w", i, err))
				return
			}

			size := int32(binary.LittleEndian.Uint32(header[:]))
			if size < 5 || size > maxDocumentSize {
				yield(nil, fmt.Errorf("document %d: invalid BSON length %d", i, size))
				return
			}

			raw := make(bson.Raw, size)
			copy(raw, header[:])

			if _, err := io.ReadFull(r, raw[4:]); err != nil {
				if err == io.EOF {
					err = io.ErrUnexpectedEOF
				}

				yield(nil, fmt.Errorf(
					"document %d body: %w", i, err,
				))
				return
			}

			if err := raw.Validate(); err != nil {
				yield(nil, fmt.Errorf(
					"document %d: corrupt BSON: %w", i, err,
				))
				return
			}

			if !yield(raw, nil) {
				return
			}
		}
	}
}
