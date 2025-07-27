package feeds

import (
	"bytes"
	"encoding/xml"
	"io"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/samber/lo"
)

// ExtensionElement represents a single element within an XML extension.
// It preserves the full XML structure, including attributes and nested children.
type ExtensionElement struct {
	Name       xml.Name
	Attributes XMLAttrs
	Content    string // Character data
	Children   []ExtensionElement
	CData      bool
}

type XMLAttr xml.Attr
type XMLAttrs []XMLAttr
type XMLCDataElement struct {
	XMLName xml.Name
	Attrs   []xml.Attr `xml:",any,attr"`
	Content string     `xml:",cdata"`
}

type XMLExtension struct {
	XMLAttrs   XMLAttrs           `xml:",any,attr"`
	InnerXML   []byte             `xml:",innerxml"`
	Extensions []ExtensionElement `xml:",any"` // Used for generation
}

type XMLExtensionable interface {
	Extension() *XMLExtension
}

// MarshalXML implements the xml.Marshaler interface for ExtensionElement,
// allowing for correct serialization of extension data.
func (el ExtensionElement) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if el.Content != "" && el.CData {
		if err := e.Encode(XMLCDataElement{
			XMLName: el.Name,
			Attrs:   el.Attributes.toAttr(),
			Content: el.Content,
		}); err != nil {
			return err
		}
		return nil
	}

	// Use the Name and Attributes from the struct itself, ignoring the passed 'start'
	// element, which would be based on the field name.
	startToken := xml.StartElement{Name: el.Name, Attr: el.Attributes.toAttr()}
	if err := e.EncodeToken(startToken); err != nil {
		return err
	}

	if len(el.Children) > 0 {
		for _, child := range el.Children {
			// e.Encode will call MarshalXML recursively for child ExtensionElements
			if err := e.Encode(child); err != nil {
				return err
			}
		}
	} else if el.Content != "" {
		// Encode the content as character data
		if err := e.EncodeToken(xml.CharData(el.Content)); err != nil {
			return err
		}

	}

	// Encode the end token for the element
	return e.EncodeToken(startToken.End())
}

// fixName recursively traverses an ExtensionElement and its children,
// rewriting the xml.Name to the "prefix:local" format.
func (el *ExtensionElement) fixName(parentNs map[string]string) {
	nsMap := make(map[string]string)
	maps.Copy(nsMap, parentNs)
	el.Attributes.mergeNsMap(nsMap)

	prefix := ""
	for p, u := range nsMap {
		if u == el.Name.Space {
			prefix = p
			break
		}
	}
	if prefix != "" {
		el.Name = xml.Name{Local: prefix + ":" + el.Name.Local}
	}

	for i := range el.Children {
		el.Children[i].fixName(nsMap)
	}
}

func (x *XMLAttr) UnmarshalXMLAttr(attr xml.Attr) error {
	x.Name = attr.Name
	x.Value = attr.Value
	return nil
}
func (x *XMLAttr) MarshalXMLAttr(name xml.Name) (xml.Attr, error) {
	if x == nil {
		return xml.Attr{}, nil
	}
	if x.Name.Space == "xmlns" {
		return xml.Attr{
			Name:  xml.Name{Local: "xmlns:" + x.Name.Local},
			Value: x.Value,
		}, nil
	}
	return xml.Attr{
		Name:  x.Name,
		Value: x.Value,
	}, nil
}
func (a XMLAttrs) mergeNsMap(nsMap map[string]string) {
	for _, attr := range a {
		if attr.Name.Space == "xmlns" {
			nsMap[attr.Name.Local] = attr.Value
		}
	}
}
func (a XMLAttrs) toAttr() []xml.Attr {
	attrs := make([]xml.Attr, len(a))
	for i, attr := range a {
		attrs[i], _ = attr.MarshalXMLAttr(attr.Name)
	}
	return attrs
}
func toXMLAttrs(attrs []xml.Attr) XMLAttrs {
	xmlAttrs := make(XMLAttrs, len(attrs))
	for i, attr := range attrs {
		xmlAttrs[i] = XMLAttr(attr)
	}
	return xmlAttrs
}

func (e *XMLExtension) Extension() *XMLExtension {
	return e
}

// parseExtensions parses the XML attributes and inner XML to build the Extensions map.
func (e *XMLExtension) parseExtensions(parentNs map[string]string) *XMLExtension {
	extensions := &XMLExtension{
		XMLAttrs: e.XMLAttrs,
	}

	nsMap := make(map[string]string)
	maps.Copy(nsMap, parentNs)
	e.XMLAttrs.mergeNsMap(nsMap)

	extensions.Extensions = lo.Filter(e.Extensions, func(ext ExtensionElement, _ int) bool {
		return ext.Name.Local != ""
	})

	if len(extensions.Extensions) == 0 {
		decoder := xml.NewDecoder(bytes.NewReader(e.InnerXML))
		var current *ExtensionElement
		var stack []*ExtensionElement

		for {
			token, err := decoder.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil
			}

			switch t := token.(type) {
			case xml.StartElement:
				// Skip standard atom elements that might appear in InnerXML
				if t.Name.Space == "" {
					// consume the element
					depth := 1
					for {
						tok, err := decoder.Token()
						if err == io.EOF {
							break
						}
						if err != nil {
							return nil
						}
						switch tok.(type) {
						case xml.StartElement:
							depth++
						case xml.EndElement:
							depth--
						}
						if depth == 0 {
							break
						}
					}
					continue
				}

				el := ExtensionElement{
					Name:       t.Name,
					Attributes: toXMLAttrs(t.Attr),
				}

				// Resolve namespace
				if url, ok := nsMap[el.Name.Space]; ok {
					el.Name.Space = url
				}

				if current != nil {
					stack = append(stack, current)
					current.Children = append(current.Children, el)
				}
				current = &el

			case xml.CharData:
				if current != nil {
					content := strings.TrimSpace(string(t))
					if len(content) > 0 {
						current.Content = content
					}
				}

			case xml.EndElement:
				if current != nil {
					if len(stack) == 0 {
						extensions.Extensions = append(extensions.Extensions, *current)

						current = nil
					} else {
						current = stack[len(stack)-1]
						stack = stack[:len(stack)-1]
					}
				}
			}
		}
	}

	for i := range extensions.Extensions {
		ele := &extensions.Extensions[i]
		ele.fixName(nsMap)
	}

	extensions.XMLAttrs = lo.UniqBy(e.XMLAttrs, func(attr XMLAttr) xml.Name {
		return attr.Name
	})

	return extensions
}
func (e *XMLExtension) mergeExtensions(other *XMLExtension) *XMLExtension {
	return &XMLExtension{
		Extensions: append(e.Extensions, other.Extensions...),
		XMLAttrs:   append(e.XMLAttrs, other.XMLAttrs...),
	}
}

// unmarshalXML is a generic XML unmarshaler for structs that implement the Extensionable interface.
// It uses reflection to build a map of standard fields and then manually processes an XML stream,
// dispatching elements to the correct struct field or to the extension bucket.
func unmarshalXML(d *xml.Decoder, start xml.StartElement, v XMLExtensionable) error {
	// Build maps of XML names to struct fields for standard elements and attributes.
	fieldMap := make(map[xml.Name]reflect.Value)
	attrMap := make(map[xml.Name]reflect.Value)
	val := reflect.ValueOf(v).Elem()
	typ := val.Type()

	defaultNs, _ := lo.Find(start.Attr, func(attr xml.Attr) bool {
		return attr.Name.Space == "" && attr.Name.Local == "xmlns"
	})
	if defaultNs.Value != "" {
		d.DefaultSpace = defaultNs.Value
	}

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		tag := field.Tag.Get("xml")
		if tag == "-" {
			continue
		}

		parts := strings.Split(tag, ",")
		nameParts := strings.Split(parts[0], " ")
		name := xml.Name{}
		if len(nameParts) == 2 {
			name.Space = nameParts[0]
			name.Local = nameParts[1]
		} else {
			name.Local = nameParts[0]
		}

		isAttr := slices.Contains(parts[1:], "attr")

		if isAttr {
			attrMap[name] = val.Field(i)
		} else {
			name.Space = d.DefaultSpace
			fieldMap[name] = val.Field(i)
		}
	}

	// Assign attributes from the start element to the struct fields.
	for _, attr := range start.Attr {
		if field, ok := attrMap[attr.Name]; ok && field.CanSet() {
			field.SetString(attr.Value)
		}
	}

	exts := v.Extension()
	exts.XMLAttrs = toXMLAttrs(start.Attr)

	// Loop through the XML tokens until we find the end element.
	for {
		token, err := d.Token()
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}

		switch t := token.(type) {
		case xml.StartElement:
			// If the element is a known standard field, decode it into the struct.
			if field, ok := fieldMap[t.Name]; ok && field.CanSet() {
				if err := d.DecodeElement(field.Addr().Interface(), &t); err != nil {
					return err
				}
			} else {
				// Otherwise, treat it as an extension.
				// Manually decode the extension element to preserve its full structure.
				var ext ExtensionElement
				if err := decodeExtensionElement(d, &t, &ext); err != nil {
					return err
				}

				// Manually resolve the namespace from the parent element's attributes.
				for _, attr := range start.Attr {
					if attr.Name.Space == "xmlns" && attr.Name.Local == ext.Name.Space {
						ext.Name.Space = attr.Value
						break
					}
				}

				exts.Extensions = append(exts.Extensions, ext)
			}
		case xml.EndElement:
			if t == start.End() {
				return nil
			}
		}
	}
	return nil
}

// decodeExtensionElement recursively decodes a single XML element and its children
// into an ExtensionElement struct.
func decodeExtensionElement(d *xml.Decoder, start *xml.StartElement, el *ExtensionElement) error {
	el.Name = start.Name
	el.Attributes = toXMLAttrs(start.Attr)

	for {
		token, err := d.Token()
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}

		switch t := token.(type) {
		case xml.StartElement:
			var child ExtensionElement
			if err := decodeExtensionElement(d, &t, &child); err != nil {
				return err
			}
			el.Children = append(el.Children, child)
		case xml.CharData:
			el.Content = string(t)
		case xml.EndElement:
			if len(el.Children) > 0 {
				el.Content = ""
			}
			if t.Name == start.Name {
				return nil
			}
		}
	}
	return nil
}

var (
	_ XMLExtensionable    = (*XMLExtension)(nil)
	_ xml.Marshaler       = (*ExtensionElement)(nil)
	_ xml.MarshalerAttr   = (*XMLAttr)(nil)
	_ xml.UnmarshalerAttr = (*XMLAttr)(nil)
)
