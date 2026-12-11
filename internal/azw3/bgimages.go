package azw3

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/seapy/kindle-cli/internal/epub"
)

// Fixed-layout comics are often built as one page per document, each an
// empty <div id="pageNNN"> painted by a stylesheet rule
// (#pageNNN { background-image: url(…) }), sometimes with the page's text
// laid over it at opacity 0 for search. Only <img> images are carried into
// the book, so those pages came out blank. Like svgToImg, bgPageToImg turns
// such a page element into a plain <img>. When most documents are such
// pages, the book's stylesheet is replaced by imagePageCSS: it pins the body
// and every page to absolute pixel positions, which leaves nothing in the
// normal flow and Kindle refuses to open the book.

// imagePageCSS fits each page image to the screen.
const imagePageCSS = `body{margin:0;padding:0;text-align:center}
img.page{display:block;margin:0 auto;max-width:100%;max-height:100%}`

var bgRuleRe = regexp.MustCompile(`#([A-Za-z0-9_-]+)\s*\{[^}]*?background-image\s*:\s*url\(\s*["']?([^"')]+?)["']?\s*\)`)

// backgroundImages maps element ids to the zip path of the image their
// "#id { background-image: url(…) }" rule paints, for images in the book.
func backgroundImages(book *epub.Book) map[string]string {
	bg := map[string]string{}
	for i, css := range book.CSS {
		cssPath := ""
		if i < len(book.CSSPaths) {
			cssPath = book.CSSPaths[i]
		}
		for _, m := range bgRuleRe.FindAllStringSubmatch(css, -1) {
			p := epub.ResolveRelative(cssPath, m[2])
			if _, ok := book.Images[p]; ok {
				bg[m[1]] = p
			}
		}
	}
	return bg
}

// bgPageToImg returns an <img> for an element painted by a background-image
// rule whose own content is empty or hidden (opacity 0). Nil for anything
// else, so elements with readable content are never replaced. The id is not
// carried over, so the page's absolute-positioning rule cannot reach the
// image when the book's stylesheet is kept; links to it fall back to the
// document's start.
func (c *converter) bgPageToImg(n *html.Node) *html.Node {
	id := attr(n, "id")
	img, ok := c.bgImages[id]
	if !ok || id == "" || hasVisibleContent(n) {
		return nil
	}
	ref := c.embedPath(img)
	if ref == "" {
		return nil
	}
	c.bgPages++
	return &html.Node{
		Type:     html.ElementNode,
		DataAtom: atom.Img,
		Data:     "img",
		Attr:     []html.Attribute{{Key: "src", Val: ref}, {Key: "alt", Val: ""}, {Key: "class", Val: "page"}},
	}
}

// bookCSS is the stylesheet flow: the book's own, minus embedded fonts, or
// imagePageCSS when most documents are background-image pages.
func (c *converter) bookCSS() string {
	if c.bgPages*2 > len(c.book.Chapters) {
		return imagePageCSS
	}
	return stripFontFaces(strings.Join(c.book.CSS, "\n"))
}

// hasVisibleContent reports whether n holds an image or text that is not
// inside an element styled opacity:0.
func hasVisibleContent(n *html.Node) bool {
	for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
		switch ch.Type {
		case html.TextNode:
			if strings.TrimSpace(ch.Data) != "" {
				return true
			}
		case html.ElementNode:
			if ch.DataAtom == atom.Img || ch.DataAtom == atom.Svg || ch.Data == "svg" {
				return true
			}
			if !isTransparent(ch) && hasVisibleContent(ch) {
				return true
			}
		}
	}
	return false
}

var opacityZeroRe = regexp.MustCompile(`(?:^|;)\s*opacity\s*:\s*0(?:\.0*)?\s*(?:;|$)`)

func isTransparent(n *html.Node) bool {
	return opacityZeroRe.MatchString(attr(n, "style"))
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Namespace == "" && a.Key == key {
			return a.Val
		}
	}
	return ""
}
