package feeds

import (
	"encoding/xml"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

const atomExtendedXML = `<?xml version="1.0" encoding="utf-8"?>
<feed xmlns="http://www.w3.org/2005/Atom" xmlns:media="http://search.yahoo.com/mrss/">
  <title>Extended Feed</title>
  <entry>
    <title>An entry with media</title>
    <media:group>
      <media:content url="http://www.example.com/video.mp4" type="video/mp4" />
      <media:thumbnail url="http://www.example.com/thumb.jpg" />
    </media:group>
    <dc:creator xmlns:dc="http://purl.org/dc/elements/1.1/">John Doe</dc:creator>
  </entry>
</feed>
`

func TestAtomExtensionParsingAndGeneration(t *testing.T) {
	feed, err := Parse([]byte(atomExtendedXML))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if len(feed.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(feed.Items))
	}

	expectedFeedExtensions := XMLExtension{
		XMLAttrs: XMLAttrs{
			XMLAttr{
				Name:  xml.Name{Local: "xmlns"},
				Value: "http://www.w3.org/2005/Atom",
			},
			XMLAttr{
				Name:  xml.Name{Space: "xmlns", Local: "media"},
				Value: "http://search.yahoo.com/mrss/",
			},
		},
		InnerXML:   []uint8(nil),
		Extensions: []ExtensionElement(nil),
	}
	if !reflect.DeepEqual(feed.Extensions, expectedFeedExtensions) {
		t.Errorf("Feed extensions mismatch:\ngot:  %#v\nwant: %#v", feed.Extensions, expectedFeedExtensions)
	}

	item := feed.Items[0]
	// if item.Extensions == nil {
	// 	t.Fatal("item.Extensions should not be nil")
	// }
	// t.Log(feed.ToAtom())

	// A more thorough check could be done here, for example, deep equality check
	expectedItemExtensions := XMLExtension{
		XMLAttrs: XMLAttrs{},
		InnerXML: []uint8(nil),
		Extensions: []ExtensionElement{
			{
				Name:       xml.Name{Space: "http://search.yahoo.com/mrss/", Local: "group"},
				Attributes: XMLAttrs{},
				Children: []ExtensionElement{
					{
						Name: xml.Name{Space: "http://search.yahoo.com/mrss/", Local: "content"},
						Attributes: XMLAttrs{
							{
								Name:  xml.Name{Local: "url"},
								Value: "http://www.example.com/video.mp4",
							},
							{
								Name:  xml.Name{Local: "type"},
								Value: "video/mp4",
							},
						},
					},
					{
						Name: xml.Name{Space: "http://search.yahoo.com/mrss/", Local: "thumbnail"},
						Attributes: XMLAttrs{
							{
								Name:  xml.Name{Local: "url"},
								Value: "http://www.example.com/thumb.jpg",
							},
						},
					},
				},
			},
			{
				Name: xml.Name{Space: "http://purl.org/dc/elements/1.1/", Local: "creator"},
				Attributes: XMLAttrs{
					{
						Name:  xml.Name{Space: "xmlns", Local: "dc"},
						Value: "http://purl.org/dc/elements/1.1/",
					},
				},
				Content: "John Doe",
			},
		},
	}
	if !reflect.DeepEqual(item.Extensions, expectedItemExtensions) {
		t.Errorf("Item Extensions mismatch:\ngot:  %#v\nwant: %#v", item.Extensions, expectedItemExtensions)
	}

	atomXML, err := feed.ToAtom()
	if err != nil {
		t.Fatalf("ToAtom() error = %v", err)
	}

	// Basic checks for namespace and element presence
	if !strings.Contains(atomXML, `xmlns:media="http://search.yahoo.com/mrss/"`) {
		t.Errorf("missing media namespace declaration in feed output:\n%s", atomXML)
	}
	if !strings.Contains(atomXML, `xmlns:dc="http://purl.org/dc/elements/1.1/"`) {
		t.Errorf("missing dc namespace declaration in feed output:\n%s", atomXML)
	}
	if !strings.Contains(atomXML, `<media:group>`) {
		t.Errorf("missing <media:group> tag in entry output:\n%s", atomXML)
	}
	if !strings.Contains(atomXML, `<dc:creator xmlns:dc="http://purl.org/dc/elements/1.1/">John Doe</dc:creator>`) {
		t.Errorf("missing or incorrect <dc:creator> tag in entry output:\n%s", atomXML)
	}
	if !strings.Contains(atomXML, `url="http://www.example.com/video.mp4"`) {
		t.Errorf("missing url attribute in media:content output:\n%s", atomXML)
	}
	t.Log(atomXML)

}

const rssExtendedXML = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:media="http://search.yahoo.com/mrss/">
  <channel>
    <title>Extended RSS Feed</title>
    <link>http://example.com/</link>
    <description>A feed with extensions</description>
    <dc:creator>Channel Creator</dc:creator>
    <item>
      <title>An item with media</title>
      <content:encoded><![CDATA[<p>This is the full content.</p>]]></content:encoded>
      <media:group>
        <media:content url="http://www.example.com/video.mp4" type="video/mp4"/>
        <media:thumbnail url="http://www.example.com/thumb.jpg"/>
      </media:group>
    </item>
  </channel>
</rss>
`

func TestRssExtensionParsingAndGeneration(t *testing.T) {
	// 1. Test Parsing
	parsedFeed, err := Parse([]byte(rssExtendedXML))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if len(parsedFeed.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(parsedFeed.Items))
	}

	if parsedFeed.Link.Href != "http://example.com/" {
		t.Errorf("unexpected feed link:\ngot:  %q\nwant: %q", parsedFeed.Link.Href, "http://example.com/")
	}

	expectedChannelExtensions := XMLExtension{
		XMLAttrs: XMLAttrs{
			XMLAttr{
				Name:  xml.Name{Space: "xmlns", Local: "content"},
				Value: "http://purl.org/rss/1.0/modules/content/",
			},
			XMLAttr{
				Name:  xml.Name{Space: "xmlns", Local: "dc"},
				Value: "http://purl.org/dc/elements/1.1/",
			},
			XMLAttr{
				Name:  xml.Name{Space: "xmlns", Local: "media"},
				Value: "http://search.yahoo.com/mrss/",
			},
		},
		InnerXML: []uint8(nil),
		Extensions: []ExtensionElement{
			{
				Name:       xml.Name{Space: "http://purl.org/dc/elements/1.1/", Local: "creator"},
				Attributes: XMLAttrs{},
				Content:    "Channel Creator",
			},
		},
	}
	if !reflect.DeepEqual(parsedFeed.Extensions, expectedChannelExtensions) {
		t.Errorf("Channel extensions mismatch:\ngot:  %#v\nwant: %#v", parsedFeed.Extensions, expectedChannelExtensions)
	}

	// Check item-level extensions
	item := parsedFeed.Items[0]
	expectedItemExtensions := XMLExtension{
		XMLAttrs: XMLAttrs{},
		Extensions: []ExtensionElement{
			{
				Name:       xml.Name{Space: "http://purl.org/rss/1.0/modules/content/", Local: "encoded"},
				Attributes: XMLAttrs{},
				Content:    "<p>This is the full content.</p>",
			},
			{
				Name:       xml.Name{Space: "http://search.yahoo.com/mrss/", Local: "group"},
				Attributes: XMLAttrs{},
				Children: []ExtensionElement{
					{
						Name: xml.Name{Space: "http://search.yahoo.com/mrss/", Local: "content"},
						Attributes: XMLAttrs{
							{
								Name:  xml.Name{Local: "url"},
								Value: "http://www.example.com/video.mp4",
							},
							{
								Name:  xml.Name{Local: "type"},
								Value: "video/mp4",
							},
						},
					},
					{
						Name: xml.Name{Space: "http://search.yahoo.com/mrss/", Local: "thumbnail"},
						Attributes: XMLAttrs{
							{
								Name:  xml.Name{Local: "url"},
								Value: "http://www.example.com/thumb.jpg",
							},
						},
					},
				},
			},
		},
	}
	if !reflect.DeepEqual(item.Extensions, expectedItemExtensions) {
		t.Errorf("Item extensions mismatch:\ngot:  %#v\nwant: %#v", item.Extensions, expectedItemExtensions)
	}

	// 2. Test Generation
	generatedRss, err := parsedFeed.ToRss()
	if err != nil {
		t.Fatalf("ToRss() error = %v", err)
	}
	t.Log(generatedRss)

	// Basic checks for namespace and element presence
	if !strings.Contains(generatedRss, `xmlns:dc="http://purl.org/dc/elements/1.1/"`) {
		t.Errorf("missing dc namespace declaration in rss output:\n%s", generatedRss)
	}
	if !strings.Contains(generatedRss, `<dc:creator>Channel Creator</dc:creator>`) {
		t.Errorf("missing or incorrect <dc:creator> tag in channel output:\n%s", generatedRss)
	}
	if !strings.Contains(generatedRss, `<content:encoded><![CDATA[<p>This is the full content.</p>]]></content:encoded>`) {
		t.Errorf("missing or incorrect <content:encoded> tag in item output:\n%s", generatedRss)
	}
	if !strings.Contains(generatedRss, `<media:group>`) {
		t.Errorf("missing <media:group> tag in item output:\n%s", generatedRss)
	}
}

const rssLinkExtendedXML = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">
  <channel>
    <title>Extended RSS Feed</title>
    <link>http://example.com/</link>
    <description>A feed with extensions</description>
	<atom:link href="/i/?a=rss&amp;get=f_29&amp;rid=6880a7e84e482" rel="self" type="application/rss+xml" />
  </channel>
</rss>
`

func TestRssLinkExtensionParsing(t *testing.T) {
	// 1. Test Parsing
	parsedFeed, err := Parse([]byte(rssLinkExtendedXML))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	// Check channel-level extensions
	expectedChannelExtensions := XMLExtension{
		XMLAttrs: XMLAttrs{
			XMLAttr{
				Name:  xml.Name{Space: "xmlns", Local: "atom"},
				Value: "http://www.w3.org/2005/Atom",
			},
		},
		Extensions: []ExtensionElement{
			{
				Name: xml.Name{Space: "http://www.w3.org/2005/Atom", Local: "link"},
				Attributes: XMLAttrs{
					{
						Name:  xml.Name{Local: "href"},
						Value: "/i/?a=rss&get=f_29&rid=6880a7e84e482",
					},
					{
						Name:  xml.Name{Local: "rel"},
						Value: "self",
					},
					{
						Name:  xml.Name{Local: "type"},
						Value: "application/rss+xml",
					},
				},
			},
		},
	}
	if !reflect.DeepEqual(parsedFeed.Extensions, expectedChannelExtensions) {
		t.Errorf("Channel extensions mismatch:\ngot:  %#v\nwant: %#v", parsedFeed.Extensions, expectedChannelExtensions)
	}

	if parsedFeed.Link.Href != "http://example.com/" {
		t.Errorf("unexpected feed link:\ngot:  %q\nwant: %q", parsedFeed.Link.Href, "http://example.com/")
	}

	t.Log(parsedFeed.ToRss())
}

const rssContentEncodedXML = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/">
  <channel>
    <title>RSS Feed with Content</title>
    <link>http://example.com/</link>
    <description>A feed with content:encoded</description>
    <item>
      <title>An item with content</title>
      <link>http://example.com/item</link>
      <description>This is the summary.</description>
      <content:encoded><![CDATA[<p>This is the <strong>full</strong> content.</p>]]></content:encoded>
    </item>
  </channel>
</rss>
`

func TestRssContentEncodedRoundtrip(t *testing.T) {
	// 1. Test Parsing (RSS -> Feed)
	parsedFeed, err := Parse([]byte(rssContentEncodedXML))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if len(parsedFeed.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(parsedFeed.Items))
	}

	item := parsedFeed.Items[0]
	expectedContent := "<p>This is the <strong>full</strong> content.</p>"
	if item.Content != expectedContent {
		t.Errorf("Item.Content mismatch:\ngot:  %q\nwant: %q", item.Content, expectedContent)
	}

	parsedFeed.Extensions.XMLAttrs = make(XMLAttrs, 0)

	// 2. Test Generation (Feed -> RSS)
	generatedRss, err := parsedFeed.ToRss()
	if err != nil {
		t.Fatalf("ToRss() error = %v", err)
	}
	t.Log(generatedRss)

	// Since we are not using CDATA, the content will be XML-escaped.
	if !strings.Contains(generatedRss, fmt.Sprintf("<content:encoded><![CDATA[%s]]></content:encoded>", item.Content)) {
		t.Errorf("missing or incorrect <content:encoded> tag in generated RSS output:\n%s", generatedRss)
	}
}
