package odtxt_test

import (
	"archive/zip"
	"bytes"
	"io"
	"testing"

	"github.com/lu4p/cat/odtxt"
)

const test = "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed id ex nec risus venenatis viverra. Cras condimentum dolor vitae dictum rutrum. Etiam viverra sit amet mi at lacinia.\n"

func TestTxt(t *testing.T) {
	txt, err := odtxt.ToStr("../test/test.odt")
	if err != nil {
		t.Error(".odt failed:", err)
	} else if txt == test {
		t.Log(".odt success")
	} else {
		t.Error(".odt does not match test:", txt, test)
	}
	_, err = odtxt.ToStr("./test/nonexistent")
	if err == nil {
		t.Error("Nonexisting file does not throw error")
	}
	_, err = odtxt.BytesToStr(nil)
	if err == nil {
		t.Error("Invalid zip file does not throw error")
	}

	_, err = odtxt.ToStr("../test/test.docx")
	if err == nil {
		t.Error("Does not return error for .docx")
	}
}

func TestParagraphSpans(t *testing.T) {
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	content, err := archive.Create("content.xml")
	if err != nil {
		t.Fatal(err)
	}
	_, err = io.WriteString(content, `<office:document-content xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0">
		<office:body><office:text>
			<text:p>Before <text:span>A &amp; <text:span>B</text:span></text:span> after</text:p>
			<text:p><text:span>One</text:span><text:span>Two</text:span></text:p>
		</office:text></office:body>
	</office:document-content>`)
	if err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}

	got, err := odtxt.BytesToStr(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if want := "Before A & B after\nOneTwo\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
