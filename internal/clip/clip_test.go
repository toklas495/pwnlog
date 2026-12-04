package clip

import (
	"encoding/base64"
	"reflect"
	"testing"
)

func TestImageExt(t *testing.T) {
	if ImageExt([]byte{0xFF, 0xD8, 0xFF}) != ".jpg" || ImageExt([]byte{0x89, 'P', 'N', 'G'}) != ".png" || ImageExt(nil) != ".png" {
		t.Fatal("ImageExt wrong")
	}
}

func TestParseURIList(t *testing.T) {
	in := "# comment\nfile:///home/u/My%20Shot.png\r\nhttps://example.com/x.png\nfile://localhost/tmp/a.txt\n\n"
	want := []string{"/home/u/My Shot.png", "/tmp/a.txt"}
	if got := parseURIList(in); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}

func TestParseOsascriptData(t *testing.T) {
	got := parseOsascriptData("«data PNGf89504E470D0A»\n")
	if !reflect.DeepEqual(got, []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A}) {
		t.Fatalf("got %x", got)
	}
	if parseOsascriptData("garbage") != nil {
		t.Fatal("garbage should be nil")
	}
}

func TestParseWindowsOutput(t *testing.T) {
	b := func(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }
	c := parseWindowsOutput("TEXT:" + b("line1\r\nline2 ü") + "\r\n")
	if c.Kind != KindText || c.Text != "line1\r\nline2 ü" {
		t.Fatalf("text: %+v", c)
	}
	c = parseWindowsOutput("FILE:" + b(`C:\a b\x.txt`) + "\nFILE:" + b(`C:\y.png`) + "\n")
	if c.Kind != KindFiles || len(c.Files) != 2 || c.Files[0] != `C:\a b\x.txt` {
		t.Fatalf("files: %+v", c)
	}
	c = parseWindowsOutput("IMG:" + base64.StdEncoding.EncodeToString([]byte{1, 2, 3}))
	if c.Kind != KindImage || len(c.Image) != 3 {
		t.Fatalf("img: %+v", c)
	}
	if parseWindowsOutput("").Kind != KindNone {
		t.Fatal("empty should be none")
	}
}
