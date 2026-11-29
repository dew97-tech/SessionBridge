package pathmap

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

// Same cases as phase0/test_cv0.py.
var pm = Map{{`G:\Office Work Kandari`, "/home/david/Documents/office-works"}, {`C:\Users\DEW`, "/home/david"}}

func TestPath(t *testing.T) {
	cases := []struct {
		in, target, want string
		ok               bool
	}{
		{`G:\Office Work Kandari\seo\api`, "linux", "/home/david/Documents/office-works/seo/api", true},
		{`C:\Users\DEW\projects\x`, "linux", "/home/david/projects/x", true},
		{"g:/office work kandari/CV", "linux", "/home/david/Documents/office-works/CV", true},
		{`C:\Users\DEWX\a`, "linux", `C:\Users\DEWX\a`, false},
		{`C:\Users\DEW`, "linux", "/home/david", true},
		{"/home/david/Documents/office-works/seo", "windows", `G:\Office Work Kandari\seo`, true},
		{"/home/david/.claude", "windows", `C:\Users\DEW\.claude`, true},
		{"/opt/x", "linux", "/opt/x", true},
		{`D:\x`, "linux", `D:\x`, false},
		{"/srv/x", "windows", "/srv/x", false},
	}
	for _, c := range cases {
		if got, ok := pm.Path(c.in, c.target); got != c.want || ok != c.ok {
			t.Errorf("Path(%q,%s) = %q,%v want %q,%v", c.in, c.target, got, ok, c.want, c.ok)
		}
	}
	if got, _ := (Map{{`C:\`, "/mnt/c"}}).Path(`C:\foo`, "linux"); got != "/mnt/c/foo" {
		t.Errorf("drive root: %q", got)
	}
}

func TestURI(t *testing.T) {
	for _, u := range []string{"file:///g:/Office%20Work%20Kandari/JB%20Site", "file:///g%3A/Office%20Work%20Kandari/JB%20Site"} {
		if got, _ := pm.URI(u, "linux"); got != "file:///home/david/Documents/office-works/JB%20Site" {
			t.Errorf("URI(%q) = %q", u, got)
		}
	}
	back, _ := pm.URI("file:///home/david/Documents/office-works/JB%20Site", "windows")
	if back != "file:///g%3A/Office%20Work%20Kandari/JB%20Site" {
		t.Errorf("to windows: %q", back)
	}
}

func TestRelocate(t *testing.T) {
	// Windows session chosen to land in a different Linux project folder; other paths use the map.
	rw := Relocate(`G:\Office Work Kandari\RigNexus Laravel`, "/home/david/code/rignexus/", "linux", pm.For("linux"))
	cases := map[string]string{
		`G:\Office Work Kandari\RigNexus Laravel`:           "/home/david/code/rignexus",
		`g:/office work kandari/rignexus laravel/app/x.php`: "/home/david/code/rignexus/app/x.php",
		`G:\Office Work Kandari\seo`:                        "/home/david/Documents/office-works/seo",
		`G:\Office Work Kandari\RigNexus Laravel2\y`:        "/home/david/Documents/office-works/RigNexus Laravel2/y",
	}
	for in, want := range cases {
		if got, ok := rw(in); !ok || got != want {
			t.Errorf("Relocate(%q) = %q,%v want %q", in, got, ok, want)
		}
	}
	// Same-OS relocation on Windows, and a URI.
	win := Relocate(`C:\old\proj`, `G:\new\proj`, "windows", Map{}.For("windows"))
	if got, _ := win(`C:\old\proj\a\b`); got != `G:\new\proj\a\b` {
		t.Errorf("windows relocate: %q", got)
	}
	if got, _ := URI("file:///c%3A/old/proj/src", "windows", win); got != "file:///g%3A/new/proj/src" {
		t.Errorf("uri relocate: %q", got)
	}
}

func TestProjectDir(t *testing.T) {
	if ProjectDir(`C:\`) != "C--" || ProjectDir("/home/david/Documents/office-works/seo") != "-home-david-Documents-office-works-seo" {
		t.Error("ProjectDir mismatch with observed folder names")
	}
}

func TestTranscriptOnlyTopLevelKeys(t *testing.T) {
	in := `{"type":"user","cwd":"C:\\Users\\DEW\\p","message":{"content":"see C:\\Users\\DEW\\p\\f.py"}}` + "\n" + `{"type":"summary",  "x": 1}` + "\n"
	out, unmapped := Transcript([]byte(in), "linux", pm.For("linux"))
	s := string(out)
	if !strings.Contains(s, `"cwd":"/home/david/p"`) || !strings.Contains(s, `see C:\\Users\\DEW\\p\\f.py`) || !strings.Contains(s, `{"type":"summary",  "x": 1}`) || len(unmapped) != 0 {
		t.Fatalf("transcript rewrite: %s %v", s, unmapped)
	}
}

func TestJSONReportsUnmapped(t *testing.T) {
	out, unmapped, err := JSON([]byte(`{"cwd":"G:\\Office Work Kandari\\x","n":["D:\\other","hello","/compact"],"k":3}`), "linux", pm.For("linux"))
	if err != nil || !strings.Contains(string(out), "/home/david/Documents/office-works/x") || len(unmapped) != 1 || unmapped[0] != `D:\other` {
		t.Fatalf("%s %v %v", out, unmapped, err)
	}
}

func TestJSONDoubleSlashStringDoesNotPanic(t *testing.T) {
	out, un, err := JSON([]byte(`{"a":"//","b":"/x"}`), "linux", Map{}.For("linux"))
	if err != nil || len(un) != 0 || !strings.Contains(string(out), `"//"`) {
		t.Fatalf("%s %v %v", out, un, err)
	}
}

func pbFieldBytes(num uint64, payload []byte) []byte {
	var b bytes.Buffer
	writeLengthField(&b, (num<<3)|2, payload)
	return b.Bytes()
}

func pbFieldVarint(num, v uint64) []byte {
	var hdr [2 * binary.MaxVarintLen64]byte
	n := binary.PutUvarint(hdr[:], num<<3)
	n += binary.PutUvarint(hdr[n:], v)
	return hdr[:n]
}

func TestProtobufRewritesNestedURIs(t *testing.T) {
	oldURI := "file:///home/david/Documents/office_works/seo"
	newURI := "file:///home/david/Documents/office"
	ws := pbFieldBytes(1, []byte(oldURI))
	meta := bytes.Join([][]byte{
		pbFieldBytes(1, ws),
		pbFieldBytes(6, []byte("conv-123")),
		pbFieldBytes(7, []byte(oldURI)),
	}, nil)
	rawSummary := bytes.Join([][]byte{
		pbFieldBytes(1, []byte("Title")),
		pbFieldVarint(2, 6),
		pbFieldBytes(9, ws),
		pbFieldBytes(17, meta),
	}, nil)

	rw := Relocate("/home/david/Documents/office_works/seo", "/home/david/Documents/office", "linux", Map{}.For("linux"))
	out, unmapped, changed := Protobuf(rawSummary, "linux", rw)
	if !changed || len(unmapped) != 0 {
		t.Fatalf("changed=%v unmapped=%v", changed, unmapped)
	}
	if bytes.Contains(out, []byte(oldURI)) {
		t.Fatalf("old URI survived in protobuf: %q", out)
	}
	if got := bytes.Count(out, []byte(newURI)); got != 3 {
		t.Fatalf("want 3 rewritten URIs, got %d", got)
	}
	if _, _, changed2 := Protobuf(out, "linux", rw); changed2 {
		t.Fatal("expected second pass to report changed=false")
	}

	dummy := []byte{0x0a, 0x0b}
	if got, _, ch := Protobuf(dummy, "linux", rw); ch || !bytes.Equal(got, dummy) {
		t.Fatalf("dummy mutated: %v %x", ch, got)
	}
}

func TestProtobufMapEntriesRewritesOnlyMatchingID(t *testing.T) {
	oldURI := "file:///home/david/Documents/office_works/seo"
	newURI := "file:///home/david/Documents/office-target"
	ws := pbFieldBytes(1, []byte(oldURI))
	entry := func(id string) []byte {
		rawSum := bytes.Join([][]byte{
			pbFieldBytes(9, ws),
			pbFieldBytes(17, pbFieldBytes(18, []byte("old-proj-id"))),
		}, nil)
		return pbFieldBytes(1, bytes.Join([][]byte{
			pbFieldBytes(1, []byte(id)),
			pbFieldBytes(2, rawSum),
		}, nil))
	}
	cache := bytes.Join([][]byte{entry("id-target"), entry("id-other")}, nil)
	rw := Relocate("/home/david/Documents/office_works/seo", "/home/david/Documents/office-target", "linux", Map{}.For("linux"))

	out, changed := ProtobufMapEntries(cache, "linux", map[string]Rewrite{"id-target": rw}, map[string]string{"id-target": "new-proj-id"})
	if !changed {
		t.Fatal("expected changed=true")
	}
	if bytes.Count(out, []byte(newURI)) != 1 || bytes.Count(out, []byte(oldURI)) != 1 {
		t.Fatalf("expected 1 rewritten and 1 untouched URI, got new=%d old=%d", bytes.Count(out, []byte(newURI)), bytes.Count(out, []byte(oldURI)))
	}
	if bytes.Count(out, []byte("new-proj-id")) != 1 || bytes.Count(out, []byte("old-proj-id")) != 1 {
		t.Fatalf("expected 1 rewritten and 1 untouched projectId")
	}
}
