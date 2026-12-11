package azw3

import (
	"strings"
	"testing"

	"github.com/seapy/kindle-cli/internal/epub"
)

func TestBackgroundImagePageBecomesImg(t *testing.T) {
	book := &epub.Book{
		Title: "만화", Author: "저자",
		CSS: []string{`body { width: 864px; }
#page001 { background-image: url("../images/p%201.png"); background-size: auto 100%; }`},
		CSSPaths: []string{"OEBPS/styles/style.css"},
		Chapters: []epub.Chapter{{
			Path: "OEBPS/html/p1.xhtml",
			HTML: []byte(`<html><body><div id="page001" style="position:absolute;width:864px">
				<div style="position:absolute;opacity:0;left:10px">HIDDEN</div></div></body></html>`),
		}},
		Images: map[string][]byte{"OEBPS/images/p 1.png": testPNG(t, 10, 10)},
	}
	chapters, c := assembleBook(t, book)
	body := joinBodies(chapters)
	if css := c.bookCSS(); css != imagePageCSS {
		t.Errorf("image-page book should get the fit-to-screen stylesheet, got %q", css)
	}
	if !strings.Contains(body, "<img") || !strings.Contains(body, "kindle:embed:0001") {
		t.Errorf("background image not embedded as an img: %s", body)
	}
	if strings.Contains(body, `id="page001"`) {
		t.Errorf("page id must not carry its absolutely positioned rule to the img: %s", body)
	}
	if strings.Contains(body, "HIDDEN") {
		t.Errorf("hidden text layer should be dropped: %s", body)
	}
}

func TestBackgroundImageKeepsVisibleContent(t *testing.T) {
	book := &epub.Book{
		Title: "본문", Author: "저자",
		CSS:      []string{`#box { background-image: url(bg.png); }`},
		CSSPaths: []string{"EPUB/style.css"},
		Chapters: []epub.Chapter{{
			Path: "EPUB/ch1.xhtml",
			HTML: []byte(`<html><body><div id="box"><p>읽을 수 있는 글</p></div></body></html>`),
		}},
		Images: map[string][]byte{"EPUB/bg.png": testPNG(t, 10, 10)},
	}
	chapters, c := assembleBook(t, book)
	body := joinBodies(chapters)
	if css := c.bookCSS(); !strings.Contains(css, "#box") {
		t.Errorf("ordinary book's stylesheet should be kept, got %q", css)
	}
	if !strings.Contains(body, "읽을 수 있는 글") || strings.Contains(body, "<img") {
		t.Errorf("element with readable text should be left alone: %s", body)
	}
}
