package pathmap

import (
	"bytes"
	"encoding/binary"
	"unicode/utf8"
)

const maxProtoDepth = 64

func Protobuf(data []byte, target string, rw Rewrite) ([]byte, []string, bool) {
	if !bytes.Contains(data, []byte("file://")) {
		return data, nil, false
	}
	out, unmapped, changed, ok := rewriteProtoMsg(data, target, rw, 0)
	if !ok || !changed {
		if !ok {
			return data, nil, false
		}
		return data, unmapped, false
	}
	return out, unmapped, true
}

func rewriteProtoMsg(data []byte, target string, rw Rewrite, depth int) ([]byte, []string, bool, bool) {
	if depth > maxProtoDepth {
		return nil, nil, false, false
	}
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
				subOut, subUnmapped, subChanged, valid := rewriteProtoMsg(sub, target, rw, depth+1)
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

func ProtobufGetString(data []byte, path []uint64) string {
	if len(path) == 0 {
		return ""
	}
	off := 0
	for off < len(data) {
		tag, n := binary.Uvarint(data[off:])
		if n <= 0 || tag>>3 == 0 {
			return ""
		}
		off += n
		switch tag & 7 {
		case 0:
			_, vn := binary.Uvarint(data[off:])
			if vn <= 0 {
				return ""
			}
			off += vn
		case 1:
			if off+8 > len(data) {
				return ""
			}
			off += 8
		case 5:
			if off+4 > len(data) {
				return ""
			}
			off += 4
		case 2:
			length, ln := binary.Uvarint(data[off:])
			if ln <= 0 || length > uint64(len(data)-off-ln) {
				return ""
			}
			off += ln
			sub := data[off : off+int(length)]
			off += int(length)
			if tag>>3 == path[0] {
				if len(path) == 1 {
					if utf8.Valid(sub) {
						return string(sub)
					}
					return ""
				}
				return ProtobufGetString(sub, path[1:])
			}
		default:
			return ""
		}
	}
	return ""
}

func ProtobufSetField(data []byte, path []uint64, value string) ([]byte, bool) {
	if len(path) == 0 || value == "" {
		return data, false
	}
	var out bytes.Buffer
	changed := false
	off := 0
	for off < len(data) {
		fieldStart := off
		tag, n := binary.Uvarint(data[off:])
		if n <= 0 || tag>>3 == 0 {
			return data, false
		}
		off += n
		switch tag & 7 {
		case 0:
			_, vn := binary.Uvarint(data[off:])
			if vn <= 0 {
				return data, false
			}
			off += vn
			out.Write(data[fieldStart:off])
		case 1:
			if off+8 > len(data) {
				return data, false
			}
			off += 8
			out.Write(data[fieldStart:off])
		case 5:
			if off+4 > len(data) {
				return data, false
			}
			off += 4
			out.Write(data[fieldStart:off])
		case 2:
			length, ln := binary.Uvarint(data[off:])
			if ln <= 0 || length > uint64(len(data)-off-ln) {
				return data, false
			}
			off += ln
			sub := data[off : off+int(length)]
			off += int(length)
			if tag>>3 == path[0] {
				if len(path) == 1 {
					if string(sub) != value {
						writeLengthField(&out, tag, []byte(value))
						changed = true
						continue
					}
				} else if subOut, subChanged := ProtobufSetField(sub, path[1:], value); subChanged {
					writeLengthField(&out, tag, subOut)
					changed = true
					continue
				}
			}
			out.Write(data[fieldStart:off])
		default:
			return data, false
		}
	}
	if !changed {
		return data, false
	}
	return out.Bytes(), true
}

func ProtobufMapEntries(data []byte, target string, rwByID map[string]Rewrite, projectIDByID map[string]string) ([]byte, bool) {
	if len(data) == 0 || (len(rwByID) == 0 && len(projectIDByID) == 0) {
		return data, false
	}
	var out bytes.Buffer
	changed := false
	off := 0
	for off < len(data) {
		fieldStart := off
		tag, n := binary.Uvarint(data[off:])
		if n <= 0 || tag>>3 == 0 {
			return data, false
		}
		off += n
		wt := tag & 7
		switch wt {
		case 0:
			_, vn := binary.Uvarint(data[off:])
			if vn <= 0 {
				return data, false
			}
			off += vn
			out.Write(data[fieldStart:off])
		case 1:
			if off+8 > len(data) {
				return data, false
			}
			off += 8
			out.Write(data[fieldStart:off])
		case 5:
			if off+4 > len(data) {
				return data, false
			}
			off += 4
			out.Write(data[fieldStart:off])
		case 2:
			length, ln := binary.Uvarint(data[off:])
			if ln <= 0 || length > uint64(len(data)-off-ln) {
				return data, false
			}
			off += ln
			sub := data[off : off+int(length)]
			off += int(length)
			id := extractEntryID(sub)
			updated := sub
			entryChanged := false
			if rw := rwByID[id]; rw != nil {
				if subOut, _, subChanged := Protobuf(updated, target, rw); subChanged {
					updated = subOut
					entryChanged = true
				}
			}
			if pid := projectIDByID[id]; pid != "" {
				if subOut, subChanged := ProtobufSetField(updated, []uint64{2, 17, 18}, pid); subChanged {
					updated = subOut
					entryChanged = true
				}
			}
			if entryChanged {
				writeLengthField(&out, tag, updated)
				changed = true
				continue
			}
			out.Write(data[fieldStart:off])
		default:
			return data, false
		}
	}
	if !changed {
		return data, false
	}
	return out.Bytes(), true
}

func extractEntryID(entry []byte) string {
	off := 0
	for off < len(entry) {
		tag, n := binary.Uvarint(entry[off:])
		if n <= 0 || tag>>3 == 0 {
			return ""
		}
		off += n
		switch tag & 7 {
		case 0:
			_, vn := binary.Uvarint(entry[off:])
			if vn <= 0 {
				return ""
			}
			off += vn
		case 1:
			if off+8 > len(entry) {
				return ""
			}
			off += 8
		case 5:
			if off+4 > len(entry) {
				return ""
			}
			off += 4
		case 2:
			length, ln := binary.Uvarint(entry[off:])
			if ln <= 0 || length > uint64(len(entry)-off-ln) {
				return ""
			}
			off += ln
			sub := entry[off : off+int(length)]
			off += int(length)
			if tag>>3 == 1 && utf8.Valid(sub) {
				return string(sub)
			}
		default:
			return ""
		}
	}
	return ""
}

// ProtobufPutBack returns live with the map entries named in ids as they are in before: changed
// ones reverted, missing ones added, and ones that before does not have dropped.
func ProtobufPutBack(live, before []byte, ids []string) ([]byte, bool) {
	liveFields, ok := protoFields(live)
	if !ok {
		return nil, false
	}
	oldFields, ok := protoFields(before)
	if !ok {
		return nil, false
	}
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = id != ""
	}
	old := map[string][]byte{}
	for _, f := range oldFields {
		if want[f.id] {
			old[f.id] = f.raw
		}
	}
	var out bytes.Buffer
	for _, f := range liveFields {
		if !want[f.id] {
			out.Write(f.raw)
			continue
		}
		out.Write(old[f.id])
		delete(old, f.id)
	}
	for _, f := range oldFields {
		if raw, ok := old[f.id]; ok {
			out.Write(raw)
			delete(old, f.id)
		}
	}
	return out.Bytes(), true
}

type protoField struct {
	raw []byte
	id  string // the entry's key, for length-delimited fields
}

func protoFields(data []byte) ([]protoField, bool) {
	var out []protoField
	for off := 0; off < len(data); {
		start := off
		tag, n := binary.Uvarint(data[off:])
		if n <= 0 || tag>>3 == 0 {
			return nil, false
		}
		off += n
		id := ""
		switch tag & 7 {
		case 0:
			_, vn := binary.Uvarint(data[off:])
			if vn <= 0 {
				return nil, false
			}
			off += vn
		case 1:
			off += 8
		case 5:
			off += 4
		case 2:
			length, ln := binary.Uvarint(data[off:])
			if ln <= 0 || length > uint64(len(data)-off-ln) {
				return nil, false
			}
			off += ln
			id = extractEntryID(data[off : off+int(length)])
			off += int(length)
		default:
			return nil, false
		}
		if off > len(data) {
			return nil, false
		}
		out = append(out, protoField{data[start:off], id})
	}
	return out, true
}
