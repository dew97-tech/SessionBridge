package pathmap

import (
	"bytes"
	"encoding/binary"
	"unicode/utf8"
)

func Protobuf(data []byte, target string, rw Rewrite) ([]byte, []string, bool) {
	if !bytes.Contains(data, []byte("file://")) {
		return data, nil, false
	}
	out, unmapped, changed, ok := rewriteProtoMsg(data, target, rw)
	if !ok || !changed {
		if !ok {
			return data, nil, false
		}
		return data, unmapped, false
	}
	return out, unmapped, true
}

func rewriteProtoMsg(data []byte, target string, rw Rewrite) ([]byte, []string, bool, bool) {
	var out bytes.Buffer
	var unmapped []string
	changed := false
	off := 0
	for off < len(data) {
		fieldStart := off
		tag, n := binary.Uvarint(data[off:])
		if n <= 0 || tag>>3 == 0 {
			return nil, nil, false, false
		}
		off += n
		wt := tag & 7
		switch wt {
		case 0:
			_, vn := binary.Uvarint(data[off:])
			if vn <= 0 {
				return nil, nil, false, false
			}
			off += vn
			out.Write(data[fieldStart:off])
		case 1:
			if off+8 > len(data) {
				return nil, nil, false, false
			}
			off += 8
			out.Write(data[fieldStart:off])
		case 5:
			if off+4 > len(data) {
				return nil, nil, false, false
			}
			off += 4
			out.Write(data[fieldStart:off])
		case 2:
			length, ln := binary.Uvarint(data[off:])
			if ln <= 0 || length > uint64(len(data)-off-ln) {
				return nil, nil, false, false
			}
			off += ln
			sub := data[off : off+int(length)]
			off += int(length)

			if isFileURI(sub) {
				mapped, ok := URI(string(sub), target, rw)
				if !ok {
					unmapped = append(unmapped, string(sub))
					out.Write(data[fieldStart:off])
				} else if mapped != string(sub) {
					writeLengthField(&out, tag, []byte(mapped))
					changed = true
				} else {
					out.Write(data[fieldStart:off])
				}
				continue
			}
			if bytes.Contains(sub, []byte("file://")) {
				subOut, subUnmapped, subChanged, valid := rewriteProtoMsg(sub, target, rw)
				if valid {
					unmapped = append(unmapped, subUnmapped...)
					if subChanged {
						writeLengthField(&out, tag, subOut)
						changed = true
						continue
					}
				}
			}
			out.Write(data[fieldStart:off])
		default:
			return nil, nil, false, false
		}
	}
	return out.Bytes(), unmapped, changed, true
}

func isFileURI(b []byte) bool {
	if !bytes.HasPrefix(b, []byte("file://")) || !utf8.Valid(b) {
		return false
	}
	for _, c := range b {
		if c < 0x20 {
			return false
		}
	}
	return true
}

func writeLengthField(buf *bytes.Buffer, tag uint64, payload []byte) {
	var hdr [2 * binary.MaxVarintLen64]byte
	n := binary.PutUvarint(hdr[:], tag)
	n += binary.PutUvarint(hdr[n:], uint64(len(payload)))
	buf.Write(hdr[:n])
	buf.Write(payload)
}
