package feeds

import (
	"encoding/xml"
	"fmt"
	"net/url"
	"time"

	"github.com/samber/lo"
)

// Generates Atom feed as XML

const ATOM_NS = "http://www.w3.org/2005/Atom"

type AtomPerson struct {
	Name  string `xml:"name,omitempty"`
	Uri   string `xml:"uri,omitempty"`
	Email string `xml:"email,omitempty"`
}

// AtomText is a Text construct that conveys human-readable text, usually in
// small quantities.
type AtomText struct {
	Type    string `xml:"type,attr,omitempty"`
	Content string `xml:",chardata"`
}

type AtomContent struct {
	XMLName xml.Name `xml:"content"`
	Content string   `xml:",chardata"`
	Type    string   `xml:"type,attr"`
}

type AtomAuthor struct {
	XMLName xml.Name `xml:"author"`
	AtomPerson
}

type AtomContributor struct {
	XMLName xml.Name `xml:"contributor"`
	AtomPerson
}

type AtomCategory struct {
	XMLName xml.Name `xml:"category"`
	Term    string   `xml:"term,attr"`
	Scheme  string   `xml:"scheme,attr,omitempty"`
	Label   string   `xml:"label,attr,omitempty"`
}

type AtomEntry struct {
	XMLName      xml.Name           `xml:"entry"`
	Title        *AtomText          `xml:"title"`   // required
	Updated      string             `xml:"updated"` // required
	Id           string             `xml:"id"`      // required
	Authors      []*AtomAuthor      `xml:"author,omitempty"`
	Categories   []*AtomCategory    `xml:"category,omitempty"`
	Content      *AtomContent       `xml:"content,omitempty"`
	Contributors []*AtomContributor `xml:"contributor,omitempty"`
	Links        []*AtomLink        `xml:"link"` // required if no child 'content' elements
	Published    string             `xml:"published,omitempty"`
	Rights       *AtomText          `xml:"rights,omitempty"`
	Source       *AtomSource        `xml:"source,omitempty"`
	Summary      *AtomText          `xml:"summary,omitempty"` // required if content has src or content is base64
	XMLExtension
}

// AtomLink defines a reference from an entry or feed to a Web resource.
type AtomLink struct {
	XMLName  xml.Name `xml:"link"`
	Href     string   `xml:"href,attr"`
	Rel      string   `xml:"rel,attr,omitempty"`
	Type     string   `xml:"type,attr,omitempty"`
	HrefLang string   `xml:"hreflang,attr,omitempty"`
	Title    string   `xml:"title,attr,omitempty"`
	Length   string   `xml:"length,attr,omitempty"`
}

// AtomFeed is the document (i.e., top-level) element of an Atom Feed Document,
// acting as a container for metadata and data associated with the feed.
type AtomFeed struct {
	XMLName      xml.Name           `xml:"feed"`
	Xmlns        string             `xml:"xmlns,attr"`
	Title        *AtomText          `xml:"title"`   // required
	Id           string             `xml:"id"`      // required
	Updated      string             `xml:"updated"` // required
	Authors      []*AtomAuthor      `xml:"author,omitempty"`
	Contributors []*AtomContributor `xml:"contributor,omitempty"`
	Categories   []*AtomCategory    `xml:"category,omitempty"`
	Generator    *AtomGenerator     `xml:"generator,omitempty"`
	Icon         string             `xml:"icon,omitempty"`
	Logo         string             `xml:"logo,omitempty"`
	Rights       *AtomText          `xml:"rights,omitempty"` // copyright used
	Subtitle     *AtomText          `xml:"subtitle,omitempty"`
	Links        []*AtomLink        `xml:"link"`
	Entries      []*AtomEntry       `xml:"entry"`
	XMLExtension
}

// AtomGenerator is an element that identifies the agent used to generate a feed,
// for debugging and other purposes.
type AtomGenerator struct {
	XMLName xml.Name `xml:"generator"`
	URI     string   `xml:"uri,attr,omitempty"`
	Version string   `xml:"version,attr,omitempty"`
	Name    string   `xml:",chardata"`
}

// AtomSource is an element that preserves metadata from a source feed, if an
// entry is copied from one feed into another.
type AtomSource struct {
	XMLName      xml.Name           `xml:"source"`
	Id           string             `xml:"id,omitempty"`
	Title        *AtomText          `xml:"title,omitempty"`
	Updated      string             `xml:"updated,omitempty"`
	Authors      []*AtomAuthor      `xml:"author,omitempty"`
	Contributors []*AtomContributor `xml:"contributor,omitempty"`
	Categories   []*AtomCategory    `xml:"category,omitempty"`
	Generator    *AtomGenerator     `xml:"generator,omitempty"`
	Icon         string             `xml:"icon,omitempty"`
	Logo         string             `xml:"logo,omitempty"`
	Rights       *AtomText          `xml:"rights,omitempty"`
	Subtitle     *AtomText          `xml:"subtitle,omitempty"`
	Links        []*AtomLink        `xml:"link,omitempty"`
}

type Atom struct {
	*Feed
}

func newAtomEntry(i *Item) *AtomEntry {
	id := i.Id
	link := i.Link
	if link == nil {
		link = &Link{}
	}
	if len(id) == 0 {
		// if there's no id set, try to create one, either from data or just a uuid
		if len(link.Href) > 0 && (!i.Created.IsZero() || !i.Updated.IsZero()) {
			dateStr := anyTimeFormat("2006-01-02", i.Updated, i.Created)
			host, path := link.Href, "/invalid.html"
			if url, err := url.Parse(link.Href); err == nil {
				host, path = url.Host, url.Path
			}
			id = fmt.Sprintf("tag:%s,%s:%s", host, dateStr, path)
		} else {
			id = "urn:uuid:" + NewUUID().String()
		}
	}
	var name, email string
	if i.Author != nil {
		name, email = i.Author.Name, i.Author.Email
	}

	link_rel := link.Rel
	if link_rel == "" {
		link_rel = "alternate"
	}
	x := &AtomEntry{
		Title:   &AtomText{Content: i.Title},
		Links:   []*AtomLink{{Href: link.Href, Rel: link_rel, Type: link.Type}},
		Id:      id,
		Updated: anyTimeFormat(time.RFC3339, i.Updated, i.Created),
	}

	// 处理分类
	if len(i.Categories) > 0 {
		x.Categories = make([]*AtomCategory, len(i.Categories))
		for j, category := range i.Categories {
			x.Categories[j] = &AtomCategory{
				Term: category,
			}
		}
	}

	// if there's a description, assume it's html
	if len(i.Description) > 0 {
		x.Summary = &AtomText{Content: i.Description, Type: "html"}
	}

	// if there's a content, assume it's html
	if len(i.Content) > 0 {
		x.Content = &AtomContent{Content: i.Content, Type: "html"}
	}

	if i.Enclosure != nil && link_rel != "enclosure" {
		x.Links = append(x.Links, &AtomLink{Href: i.Enclosure.Url, Rel: "enclosure", Type: i.Enclosure.Type, Length: i.Enclosure.Length})
	}

	if len(name) > 0 || len(email) > 0 {
		x.Authors = []*AtomAuthor{{AtomPerson: AtomPerson{Name: name, Email: email}}}
	}

	// copy extensions
	x.XMLExtension = i.Extensions

	return x
}

// create a new AtomFeed with a generic Feed struct's data
func (a *Atom) AtomFeed() *AtomFeed {
	updated := anyTimeFormat(time.RFC3339, a.Updated, a.Created)
	link := a.Link
	if link == nil {
		link = &Link{}
	}

	id := a.Id
	if id == "" {
		id = link.Href
	}

	feed := &AtomFeed{
		Xmlns:   ATOM_NS,
		Title:   &AtomText{Content: a.Title},
		Links:   []*AtomLink{{Href: link.Href, Rel: link.Rel}},
		Id:      id,
		Updated: updated,
	}

	if a.Description != "" {
		feed.Subtitle = &AtomText{Content: a.Description}
	}
	if a.Copyright != "" {
		feed.Rights = &AtomText{Content: a.Copyright}
	}

	if a.Author != nil {
		feed.Authors = []*AtomAuthor{{AtomPerson: AtomPerson{Name: a.Author.Name, Email: a.Author.Email}}}
	}

	nsMap := make(map[string]string)
	a.Extensions.XMLAttrs.mergeNsMap(nsMap)

	feed.XMLExtension = *a.Extensions.parseExtensions(nsMap)
	feed.XMLAttrs = lo.Filter(feed.XMLAttrs, func(attr XMLAttr, _ int) bool {
		return attr.Name.Local != "xmlns"
	})

	for _, e := range a.Items {
		feed.Entries = append(feed.Entries, newAtomEntry(e))
	}
	for _, e := range feed.Entries {
		e.XMLExtension = *e.XMLExtension.parseExtensions(nsMap)
	}

	return feed
}

// FeedXml returns an XML-Ready object for an Atom object
func (a *Atom) FeedXml() interface{} {
	return a.AtomFeed()
}

// FeedXml returns an XML-ready object for an AtomFeed object
func (a *AtomFeed) FeedXml() interface{} {
	return a
}

func (a *AtomFeed) ToFeed() *Feed {
	feed := &Feed{
		Id:         a.Id,
		Extensions: a.XMLExtension,
	}
	if a.Title != nil {
		feed.Title = a.Title.Content
	}
	if a.Rights != nil {
		feed.Copyright = a.Rights.Content
	}
	if a.Subtitle != nil {
		feed.Description = a.Subtitle.Content
	}
	if len(a.Authors) > 0 {
		feed.Author = &Author{Name: a.Authors[0].Name, Email: a.Authors[0].Email}
	}
	if len(a.Links) > 0 {
		feed.Link = &Link{Href: a.Links[0].Href, Rel: a.Links[0].Rel}
	}
	if updated, err := time.Parse(time.RFC3339, a.Updated); err == nil {
		feed.Updated = updated
		feed.Created = updated
	}

	// Collect all namespace declarations from the top-level feed element.
	nsMap := make(map[string]string)
	a.XMLAttrs.mergeNsMap(nsMap)
	feed.Extensions = a.XMLExtension

	for _, e := range a.Entries {
		item := &Item{
			Id:         e.Id,
			Extensions: e.XMLExtension,
		}
		if e.Title != nil {
			item.Title = e.Title.Content
		}
		if e.Summary != nil {
			item.Description = e.Summary.Content
		}
		if e.Content != nil {
			item.Content = e.Content.Content
		}
		if len(e.Authors) > 0 {
			item.Author = &Author{Name: e.Authors[0].Name, Email: e.Authors[0].Email}
		}
		if len(e.Links) > 0 {
			item.Link = &Link{Href: e.Links[0].Href, Rel: e.Links[0].Rel, Type: e.Links[0].Type}
			for _, l := range e.Links {
				if l.Rel == "enclosure" {
					item.Enclosure = &Enclosure{Url: l.Href, Length: l.Length, Type: l.Type}
					break
				}
			}
		}
		if updated, err := time.Parse(time.RFC3339, e.Updated); err == nil {
			item.Updated = updated
			item.Created = updated // Default Created to Updated
		}
		if e.Published != "" {
			if published, err := time.Parse(time.RFC3339, e.Published); err == nil {
				item.Created = published // Override with Published if it exists
			}
		}
		for _, c := range e.Categories {
			item.Categories = append(item.Categories, c.Term)
		}

		feed.Items = append(feed.Items, item)
	}

	return feed
}

func (r *AtomFeed) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	return unmarshalXML(d, start, r)
}

func (r *AtomEntry) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	return unmarshalXML(d, start, r)
}

var (
	_ XmlFeed         = (*Atom)(nil)
	_ xml.Unmarshaler = (*AtomFeed)(nil)
	_ xml.Unmarshaler = (*AtomEntry)(nil)
)
