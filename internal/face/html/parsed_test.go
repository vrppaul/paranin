package html

import (
	"cmp"
	"slices"
	"strings"
	"testing"

	xhtml "golang.org/x/net/html"
)

// The attributes a test reads a page by
const (
	languageAttribute     = "lang"
	hrefAttribute         = "href"
	sourceAttribute       = "src"
	typeAttribute         = "type"
	currentAttribute      = "aria-current"
	labelAttribute        = "aria-label"
	placeAttribute        = "data-place"
	nameAttribute         = "data-name"
	placeAddressAttribute = "data-address"
	placeCurrentAttribute = "data-current"
	placeEditedAttribute  = "data-edit"
	technologyAttribute   = "data-technology"
	hiddenAttribute       = "aria-hidden"
	roleAttribute         = "role"
	popoverAttribute      = "popover"
	opensAttribute        = "popovertarget"
	metaNameAttribute     = "name"
	metaPropertyAttribute = "property"
	contentAttribute      = "content"
	labelledByAttribute   = "aria-labelledby"
	momentAttribute       = "datetime"
	toastWordsAttribute   = "data-toast"
)

// What aria-hidden says of an element a screen reader skips
const hiddenToReader = "true"

// parsedPage is a page's markup as a browser parses it: the tree a test queries for what a page is, never its text.
func parsedPage(test *testing.T, markup string) *xhtml.Node {
	test.Helper()
	root, err := xhtml.Parse(strings.NewReader(markup))
	if err != nil {
		test.Fatalf("parse a page: %v", err)
	}
	return root
}

// elementsWhere are the elements of a tree, in document order, that a condition holds of.
func elementsWhere(root *xhtml.Node, holds func(*xhtml.Node) bool) []*xhtml.Node {
	found := []*xhtml.Node{}
	for node := range root.Descendants() {
		if node.Type == xhtml.ElementNode && holds(node) {
			found = append(found, node)
		}
	}
	return found
}

// elementsNamed are the elements of a tree with a tag, in document order.
func elementsNamed(root *xhtml.Node, tag string) []*xhtml.Node {
	return elementsWhere(root, func(node *xhtml.Node) bool { return node.Data == tag })
}

// partsNamed are the elements of a tree that the page's script finds by a data-part.
func partsNamed(root *xhtml.Node, part string) []*xhtml.Node {
	return elementsWhere(root, func(node *xhtml.Node) bool { return attributeOf(node, partAttribute) == part })
}

// attributeOf is the value of an element's attribute, none where it has none.
func attributeOf(element *xhtml.Node, key string) string {
	for _, attribute := range element.Attr {
		if attribute.Key == key {
			return attribute.Val
		}
	}
	return ""
}

// hasAttribute is whether an element has an attribute, whatever its value.
func hasAttribute(element *xhtml.Node, key string) bool {
	for _, attribute := range element.Attr {
		if attribute.Key == key {
			return true
		}
	}
	return false
}

// textContent is the text an element holds, its descendants' too, as a reader of the tree finds it.
func textContent(element *xhtml.Node) string {
	var text strings.Builder
	for node := range element.Descendants() {
		if node.Type == xhtml.TextNode {
			text.WriteString(node.Data)
		}
	}
	return text.String()
}

// readText is the text an element holds as a screen reader reads it: all but what it is told to skip.
func readText(element *xhtml.Node) string {
	var text strings.Builder
	for node := range element.Descendants() {
		if node.Type == xhtml.TextNode && !skippedByReader(node) {
			text.WriteString(node.Data)
		}
	}
	return text.String()
}

// skippedByReader is whether a screen reader skips a node, as it does all an element hidden from it holds.
func skippedByReader(node *xhtml.Node) bool {
	for ancestor := range node.Ancestors() {
		if attributeOf(ancestor, hiddenAttribute) == hiddenToReader {
			return true
		}
	}
	return false
}

// linkedFilesOf are the addresses a page's links of a relation point at, in document order.
func linkedFilesOf(root *xhtml.Node, relation string) []string {
	addresses := []string{}
	for _, link := range elementsWhere(root, func(node *xhtml.Node) bool {
		return node.Data == "link" && slices.Contains(strings.Fields(attributeOf(node, relationAttribute)), relation)
	}) {
		addresses = append(addresses, attributeOf(link, hrefAttribute))
	}
	return addresses
}

// addressesOf are the addresses of the links ("a" elements) of a tree, in document order.
func addressesOf(root *xhtml.Node) []string {
	addresses := []string{}
	for _, link := range elementsNamed(root, "a") {
		addresses = append(addresses, attributeOf(link, hrefAttribute))
	}
	return addresses
}

// soleElement is the one element of a query, the test's end where there is none or more than one.
func soleElement(test *testing.T, elements []*xhtml.Node, asked string) *xhtml.Node {
	test.Helper()
	if len(elements) != 1 {
		test.Fatalf("the page holds %d of %s, want one", len(elements), asked)
	}
	return elements[0]
}

// pageTitle is the words of a page's title in its head, which a drawing's own title in the body is not.
func pageTitle(test *testing.T, root *xhtml.Node) string {
	test.Helper()
	head := soleElement(test, elementsNamed(root, headTag), headTag)
	return textContent(soleElement(test, elementsNamed(head, titleTag), titleTag))
}

// attributesOf are the values of an attribute of elements, in their order, none for one that lacks it.
func attributesOf(elements []*xhtml.Node, key string) []string {
	values := []string{}
	for _, element := range elements {
		values = append(values, attributeOf(element, key))
	}
	return values
}

// accessibleNameOf is what a screen reader names an element by: its label, or where it has none the text it reads of
// it, its runs of space one space and none at its ends, as the accessible name's computation has it (W3C, accname).
func accessibleNameOf(element *xhtml.Node) string {
	return cmp.Or(attributeOf(element, labelAttribute), strings.Join(strings.Fields(readText(element)), " "))
}

// metaContentsOf are what a page's meta elements of a name say, in document order, read by the attribute that names
// them: "name" for the robots' line, "property" for Open Graph.
func metaContentsOf(root *xhtml.Node, key, name string) []string {
	return attributesOf(elementsWhere(root, func(node *xhtml.Node) bool {
		return node.Data == "meta" && attributeOf(node, key) == name
	}), contentAttribute)
}

// alternateAddressesOf are the addresses of a page's alternate links of a media type, in document order.
func alternateAddressesOf(root *xhtml.Node, mediaType string) []string {
	return attributesOf(elementsWhere(root, func(node *xhtml.Node) bool {
		return node.Data == "link" && attributeOf(node, relationAttribute) == "alternate" && attributeOf(node, typeAttribute) == mediaType
	}), hrefAttribute)
}

// mainOf is a page's main part, parsed: what the page shows past its head and its foot line.
func mainOf(test *testing.T, page string) *xhtml.Node {
	test.Helper()
	return soleElement(test, elementsNamed(parsedPage(test, page), mainTag), mainTag)
}

// textsOf are the texts elements hold, in their order.
func textsOf(elements []*xhtml.Node) []string {
	texts := []string{}
	for _, element := range elements {
		texts = append(texts, textContent(element))
	}
	return texts
}

// labelledNameOf is what a screen reader names an element by where another element labels it: the text of the
// elements its aria-labelledby names, none where it names none.
func labelledNameOf(root, element *xhtml.Node) string {
	names := []string{}
	for _, id := range strings.Fields(attributeOf(element, labelledByAttribute)) {
		names = append(names, textsOf(elementsWhere(root, func(node *xhtml.Node) bool { return attributeOf(node, idAttribute) == id }))...)
	}
	return strings.Join(names, " ")
}

// shownLink is a link as a reader meets it: the address it leads to and the words it reads as.
type shownLink struct {
	address string
	words   string
}

// linksOf are the links ("a" elements) of a tree, in document order, each by its address and its words.
func linksOf(root *xhtml.Node) []shownLink {
	links := []shownLink{}
	for _, link := range elementsNamed(root, linkTag) {
		links = append(links, shownLink{address: attributeOf(link, hrefAttribute), words: textContent(link)})
	}
	return links
}
