package azw3

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"io"

	"github.com/leotaku/mobi/pdb"
)

// writeDatabase writes db exactly as pdb.Database.Write does, but streams
// the records instead of collecting the whole book in one in-memory buffer
// first. That buffer grows by doubling, so a 90 MB book could need about
// twice that on top of the records themselves, more than an e-reader has.
// Records other than raw ones (text, index, cover) are encoded first to
// learn their sizes; they are small.
func writeDatabase(db pdb.Database, w io.Writer) error {
	recs := make([]pdb.RawRecord, len(db.Records))
	for i, rec := range db.Records {
		if raw, ok := rec.(pdb.RawRecord); ok {
			recs[i] = raw
			continue
		}
		var buf bytes.Buffer
		if err := rec.Write(&buf); err != nil {
			return err
		}
		recs[i] = buf.Bytes()
	}

	bw := bufio.NewWriterSize(w, 1<<16)
	rnum := len(recs)
	header := pdb.NewPalmDBHeader(db.Name, db.Date, uint16(rnum), uint32(rnum)*2-1)
	if err := binary.Write(bw, pdb.Endian, header); err != nil {
		return err
	}
	offset := pdb.PalmDBHeaderLength + pdb.RecordHeaderLength*rnum + 2
	for i, rec := range recs {
		h := pdb.RecordHeader{
			Offset:   uint32(offset),
			UniqueID: uint16(i * 2), // as pdb.Database.Write (Calibre doubles it)
		}
		if err := binary.Write(bw, pdb.Endian, h); err != nil {
			return err
		}
		offset += len(rec)
	}
	if _, err := bw.Write([]byte{0, 0}); err != nil { // 2-byte padding
		return err
	}
	for _, rec := range recs {
		if _, err := bw.Write(rec); err != nil {
			return err
		}
	}
	return bw.Flush()
}
