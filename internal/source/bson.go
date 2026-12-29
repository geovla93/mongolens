package source

import (
	"encoding/binary"
	"fmt"
	"io"
	"iter"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const maxDocumentSize = 16 << 20 // 16 MiB

// ReadBSON returns the documents in r, which holds BSON documents back to back.
// It stops at the first error. The sequence can only be ranged over once,
// because it consumes r.
//
// Only the top level of each document is checked. The contents of strings,
// arrays and embedded documents may still be corrupt, so handle errors when
// walking into them. RawValue methods such as StringValue can panic.
func ReadBSON(r io.Reader) iter.Seq2[bson.Raw, error] {
	return func(yield func(bson.Raw, error) bool) {
		for i := 1; ; i++ {
			raw, err := readDocument(r)
			if err == io.EOF {
				return
			}
			if err != nil {
				yield(nil, fmt.Errorf("document %d: %w", i, err))
				return
			}
			if !yield(raw, nil) {
				return
			}
		}
	}
}

// readDocument reads the next document from r. It returns io.EOF, unwrapped,
// only when r ends before the document starts.
func readDocument(r io.Reader) (bson.Raw, error) {
	var header [4]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		if err == io.EOF {
			return nil, err
		}
		return nil, fmt.Errorf("read length: %w", err)
	}

	size := int32(binary.LittleEndian.Uint32(header[:]))
	if size < 5 || size > maxDocumentSize {
		return nil, fmt.Errorf("invalid BSON length %d", size)
	}

	raw := make(bson.Raw, size)
	copy(raw, header[:])
	if _, err := io.ReadFull(r, raw[4:]); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return nil, fmt.Errorf("read body: %w", err)
	}

	if err := raw.Validate(); err != nil {
		return nil, fmt.Errorf("corrupt BSON: %w", err)
	}
	return raw, nil
}
