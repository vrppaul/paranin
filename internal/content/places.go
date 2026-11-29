package content

import (
	"fmt"
	"reflect"
	"strings"

	"go.yaml.in/yaml/v3"
)

// position is where a fault stands in a YAML file: the path of its field from the file's root, as the file writes it,
// and the line the field is written on. A field the file leaves out stands on the line of the mapping that should hold
// it.
type position struct {
	field string
	line  int
}

// wholeFile is the position of a fault of a file as a whole, which stands at no field and no line.
func wholeFile() position {
	return position{field: "", line: 0}
}

// unplacedField is the field a fault names where its check asked for a value the file's index holds no place of, a
// fault of the check, never of the content, which a test of the check meets as a field it did not expect.
const unplacedField = "(unplaced)"

// What a yaml tag is made of: the key, then the flags after a comma; the flag that lays a struct's fields in its
// parent's mapping; and the key that leaves a field out
const (
	tagFlagSeparator = ","
	inlineFlag       = "inline"
	skippedKey       = "-"
)

// fieldAddress is where a value of a type lies in memory: two fields of a struct may share an address, as a struct and
// its first field do, but never an address and a type.
type fieldAddress struct {
	address uintptr
	kind    reflect.Type
}

// placeIndex is the place of every value a file's YAML was decoded into, by the value's address: each fault is
// placed by the value a check holds, where the file wrote it, with no path written beside the check.
type placeIndex map[fieldAddress]position

// indexPlaces finds the place of each field of a decoded value, walking the value beside the document it came from. A
// field is at its key's path from the root, an item of a list at its index in brackets; its line is that of the node
// the file writes it with, or of the nearest node above that it has, where the file leaves it out.
func indexPlaces[Target any](target *Target, document *yaml.Node) placeIndex {
	index := placeIndex{}
	root := document
	if root != nil && root.Kind == yaml.DocumentNode && len(root.Content) > 0 {
		root = root.Content[0]
	}
	index.add(reflect.ValueOf(target).Elem(), root, position{field: "", line: lineOf(root, 0)})
	return index
}

// add records the place of a value and of every value it holds that a file writes: the fields of a struct by their
// keys, the items of a list by their indexes, what a pointer points to.
func (index placeIndex) add(value reflect.Value, node *yaml.Node, here position) {
	if node != nil && node.Kind == yaml.AliasNode {
		node = node.Alias
	}
	index[fieldAddress{address: value.Addr().Pointer(), kind: value.Type()}] = here
	kind := value.Kind()
	switch {
	case kind == reflect.Struct && !readsItself(value):
		index.addFields(value, node, here)
	case kind == reflect.Slice:
		index.addItems(value, node, here)
	case kind == reflect.Pointer && !value.IsNil():
		index.add(value.Elem(), node, here)
	}
}

// readsItself is whether a type decodes its own YAML, so what the file writes of it is no business of its fields.
func readsItself(value reflect.Value) bool {
	return value.Addr().Type().Implements(reflect.TypeFor[yaml.Unmarshaler]())
}

// addFields records the place of each field of a struct the file may write, as yaml.v3 reads them: a field by its tag's
// key, or its name in small letters where it has none, one flagged inline in its parent's mapping.
func (index placeIndex) addFields(value reflect.Value, node *yaml.Node, here position) {
	for fieldIndex := range value.NumField() {
		field := value.Type().Field(fieldIndex)
		key, flags, _ := strings.Cut(field.Tag.Get("yaml"), tagFlagSeparator)
		switch {
		case key == skippedKey || (!field.IsExported() && !field.Anonymous):
		case strings.Contains(flags, inlineFlag):
			index.add(value.Field(fieldIndex), node, here)
		default:
			if key == "" {
				key = strings.ToLower(field.Name)
			}
			held := heldBy(node, key)
			index.add(value.Field(fieldIndex), held, position{field: keyPlace(here.field, key), line: lineOf(held, here.line)})
		}
	}
}

// addItems records the place of each item of a list.
func (index placeIndex) addItems(value reflect.Value, node *yaml.Node, here position) {
	for itemIndex := range value.Len() {
		item := itemOf(node, itemIndex)
		index.add(value.Index(itemIndex), item, position{field: fmt.Sprintf(itemPlace, here.field, itemIndex), line: lineOf(item, here.line)})
	}
}

// heldBy is the node a mapping writes under a key, none where the node is no mapping or writes none.
func heldBy(node *yaml.Node, key string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	held, _ := valueOf(node, key)
	return held
}

// itemOf is the node a list writes at an index, none where the node is no list or writes none there.
func itemOf(node *yaml.Node, itemIndex int) *yaml.Node {
	if node == nil || node.Kind != yaml.SequenceNode || itemIndex >= len(node.Content) {
		return nil
	}
	return node.Content[itemIndex]
}

// lineOf is the line a node is written on, or the line given where there is no node.
func lineOf(node *yaml.Node, otherwise int) int {
	if node == nil {
		return otherwise
	}
	return node.Line
}

// at is the place of a field of a value a check holds, which its inspection indexed.
func at[Field any](inspection *inspection, field *Field) position {
	found, indexed := inspection.places[fieldAddress{address: reflect.ValueOf(field).Pointer(), kind: reflect.TypeFor[Field]()}]
	if !indexed {
		return position{field: unplacedField, line: 0}
	}
	return found
}
