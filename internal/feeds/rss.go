package feeds

// rss support
// validation done according to spec here:
//    http://cyber.law.harvard.edu/rss/rss.html

import (
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"github.com/samber/lo"
)

// private wrapper around the RssFeed which gives us the <rss>..</rss> xml
type RssFeedXml struct {
	XMLName xml.Name `xml:"rss"`
	Version string   `xml:"version,attr"`
	Channel *RssFeed
	XMLExtension
}

type RssImage struct {
	XMLName xml.Name `xml:"image"`
	Url     string   `xml:"url"`
	Title   string   `xml:"title"`
	Link    string   `xml:"link"`
	Width   int      `xml:"width,omitempty"`
	Height  int      `xml:"height,omitempty"`
}

type RssTextInput struct {
	XMLName     xml.Name `xml:"textInput"`
	Title       string   `xml:"title"`
	Description string   `xml:"description"`
	Name        string   `xml:"name"`
	Link        string   `xml:"link"`
}

type RssFeed struct {
	XMLName        xml.Name       `xml:"channel"`
	Title          string         `xml:"title"`       // required
	Link           string         `xml:"link"`        // required
	Description    string         `xml:"description"` // required
	Language       string         `xml:"language,omitempty"`
	Copyright      string         `xml:"copyright,omitempty"`
	ManagingEditor string         `xml:"managingEditor,omitempty"` // Author used
	WebMaster      string         `xml:"webMaster,omitempty"`
	PubDate        string         `xml:"pubDate,omitempty"`       // created or updated
	LastBuildDate  string         `xml:"lastBuildDate,omitempty"` // updated used
	Categories     []*RssCategory `xml:"category,omitempty"`
	Generator      string         `xml:"generator,omitempty"`
	Docs           string         `xml:"docs,omitempty"`
	Cloud          string         `xml:"cloud,omitempty"`
	Ttl            int            `xml:"ttl,omitempty"`
	Rating         string         `xml:"rating,omitempty"`
	SkipHours      string         `xml:"skipHours,omitempty"`
	SkipDays       string         `xml:"skipDays,omitempty"`
	Image          *RssImage      `xml:"image,omitempty"`
	TextInput      *RssTextInput  `xml:"textInput,omitempty"`
	Items          []*RssItem     `xml:"item"`
	XMLExtension
}

type RssItem struct {
	XMLName     xml.Name       `xml:"item"`
	Title       string         `xml:"title"`       // required
	Link        string         `xml:"link"`        // required
	Description string         `xml:"description"` // required
	Author      string         `xml:"author,omitempty"`
	Categories  []*RssCategory `xml:"category,omitempty"`
	Comments    string         `xml:"comments,omitempty"`
	Enclosure   *RssEnclosure  `xml:"enclosure,omitempty"`
	Guid        *RssGuid       `xml:"guid,omitempty"`    // Id used
	PubDate     string         `xml:"pubDate,omitempty"` // created or updated
	Source      *RssSource     `xml:"source,omitempty"`
	XMLExtension
}

type RssCategory struct {
	XMLName xml.Name `xml:"category"`
	Domain  string   `xml:"domain,attr,omitempty"`
	Value   string   `xml:",chardata"`
}

type RssSource struct {
	XMLName xml.Name `xml:"source"`
	Url     string   `xml:"url,attr"`
	Value   string   `xml:",chardata"`
}

type RssEnclosure struct {
	//RSS 2.0 <enclosure url="http://example.com/file.mp3" length="123456789" type="audio/mpeg" />
	XMLName xml.Name `xml:"enclosure"`
	Url     string   `xml:"url,attr"`
	Length  string   `xml:"length,attr"`
	Type    string   `xml:"type,attr"`
}

type RssGuid struct {
	//RSS 2.0 <guid isPermaLink="true">http://inessential.com/2002/09/01.php#a2</guid>
	XMLName     xml.Name `xml:"guid"`
	Id          string   `xml:",chardata"`
	IsPermaLink string   `xml:"isPermaLink,attr,omitempty"` // "true", "false", or an empty string
}

type Rss struct {
	*Feed
}

// create a new RssItem with a generic Item struct's data
func newRssItem(i *Item) *RssItem {
	item := &RssItem{
		Title:        i.Title,
		Description:  i.Description,
		PubDate:      anyTimeFormat(time.RFC1123Z, i.Created, i.Updated),
		XMLExtension: i.Extensions,
	}

	// If Item.Content has a value, it is the source of truth for content:encoded.
	if i.Content != "" {
		item.Extensions = lo.Filter(i.Extensions.Extensions, func(ext ExtensionElement, _ int) bool {
			return !(ext.Name.Space == "http://purl.org/rss/1.0/modules/content/" && ext.Name.Local == "encoded")
		})
		item.XMLExtension.Extensions = append(item.XMLExtension.Extensions, ExtensionElement{
			Name:    xml.Name{Space: "http://purl.org/rss/1.0/modules/content/", Local: "encoded"},
			Content: i.Content,
			CData:   true,
		})
	}

	if len(i.Categories) > 0 {
		item.Categories = make([]*RssCategory, len(i.Categories))
		for n, c := range i.Categories {
			item.Categories[n] = &RssCategory{Value: c}
		}
	}

	if i.Id != "" {
		item.Guid = &RssGuid{Id: i.Id, IsPermaLink: i.IsPermaLink}
	}
	if i.Link != nil {
		item.Link = i.Link.Href
	}
	if i.Source != nil {
		item.Source = &RssSource{Url: i.Source.Href, Value: i.Source.Href}
	}

	// Define a closure
	if i.Enclosure != nil && i.Enclosure.Type != "" && i.Enclosure.Length != "" {
		item.Enclosure = &RssEnclosure{Url: i.Enclosure.Url, Type: i.Enclosure.Type, Length: i.Enclosure.Length}
	}

	if i.Author != nil {
		item.Author = fmt.Sprintf("%s (%s)", i.Author.Email, i.Author.Name)
	}
	return item
}

// create a new RssFeed with a generic Feed struct's data
func (r *Rss) RssFeedXml() *RssFeedXml {
	pub := anyTimeFormat(time.RFC1123Z, r.Created, r.Updated)
	build := anyTimeFormat(time.RFC1123Z, r.Updated)
	author := ""
	if r.Author != nil {
		author = r.Author.Email
		if len(r.Author.Name) > 0 {
			author = fmt.Sprintf("%s (%s)", r.Author.Email, r.Author.Name)
		}
	}

	var image *RssImage
	if r.Image != nil {
		image = &RssImage{Url: r.Image.Url, Title: r.Image.Title, Link: r.Image.Link, Width: r.Image.Width, Height: r.Image.Height}
	}

	var href string
	if r.Link != nil {
		href = r.Link.Href
	}

	nsMap := make(map[string]string)
	r.Extensions.XMLAttrs.mergeNsMap(nsMap)

	channel := &RssFeed{
		Title:          r.Title,
		Link:           href,
		Description:    r.Description,
		ManagingEditor: author,
		PubDate:        pub,
		LastBuildDate:  build,
		Copyright:      r.Copyright,
		Image:          image,
	}
	channel.XMLExtension = XMLExtension{
		Extensions: r.Extensions.Extensions,
		XMLAttrs: lo.Filter(r.Extensions.XMLAttrs, func(attr XMLAttr, _ int) bool {
			return attr.Name.Space != "xmlns" && !strings.HasPrefix(attr.Name.Local, "xmlns:")
		}),
	}
	channel.XMLExtension = *channel.XMLExtension.parseExtensions(nsMap)

	feedXml := &RssFeedXml{
		Version: "2.0",
		Channel: channel,
		XMLExtension: XMLExtension{
			XMLAttrs: lo.Filter(r.Extensions.XMLAttrs, func(attr XMLAttr, _ int) bool {
				return attr.Name.Space == "xmlns" || strings.HasPrefix(attr.Name.Local, "xmlns:")
			}),
		},
	}
	for _, i := range r.Items {
		channel.Items = append(channel.Items, newRssItem(i))
		if i.Content != "" {
			nsMap["content"] = "http://purl.org/rss/1.0/modules/content/"
			feedXml.XMLAttrs = append(feedXml.XMLAttrs, XMLAttr{
				Name:  xml.Name{Space: "xmlns", Local: "content"},
				Value: "http://purl.org/rss/1.0/modules/content/",
			})
		}
	}

	feedXml.XMLExtension = *feedXml.XMLExtension.parseExtensions(nsMap)
	for _, i := range channel.Items {
		i.XMLExtension = *i.XMLExtension.parseExtensions(nsMap)
	}

	return feedXml
}

// FeedXml returns an XML-Ready object for an Rss object
func (r *Rss) FeedXml() interface{} {
	// only generate version 2.0 feeds for now
	return r.RssFeedXml()
}

// FeedXml returns an XML-ready object for an RssFeed object
func (r *RssFeed) FeedXml() interface{} {
	return &RssFeedXml{
		Version: "2.0",
		Channel: r,
	}
}

func (r *RssFeedXml) ToFeed() *Feed {
	nsMap := make(map[string]string)
	r.XMLAttrs.mergeNsMap(nsMap)
	r.Channel.XMLAttrs.mergeNsMap(nsMap)
	feed := &Feed{
		Title:       r.Channel.Title,
		Link:        &Link{Href: r.Channel.Link},
		Description: r.Channel.Description,
		Copyright:   r.Channel.Copyright,
		Extensions:  *r.XMLExtension.mergeExtensions(&r.Channel.XMLExtension),
	}
	if r.Channel.ManagingEditor != "" {
		feed.Author = &Author{Name: r.Channel.ManagingEditor}
	}
	if r.Channel.Image != nil {
		feed.Image = &Image{Url: r.Channel.Image.Url, Title: r.Channel.Image.Title, Link: r.Channel.Image.Link, Width: r.Channel.Image.Width, Height: r.Channel.Image.Height}
	}
	if pubDate, err := time.Parse(time.RFC1123Z, r.Channel.PubDate); err == nil {
		feed.Created = pubDate
	}
	if lastBuildDate, err := time.Parse(time.RFC1123Z, r.Channel.LastBuildDate); err == nil {
		feed.Updated = lastBuildDate
	}

	for _, i := range r.Channel.Items {
		item := &Item{
			Title:       i.Title,
			Link:        &Link{Href: i.Link},
			Description: i.Description,
			Extensions:  i.XMLExtension,
		}

		// Find and assign content:encoded to Item.Content
		// The original extension is kept for completeness.
		encodedContent, found := lo.Find(item.Extensions.Extensions, func(ext ExtensionElement) bool {
			return ext.Name.Space == "http://purl.org/rss/1.0/modules/content/" && ext.Name.Local == "encoded"
		})
		if found {
			item.Content = encodedContent.Content
		}

		if i.Guid != nil {
			item.Id = i.Guid.Id
			item.IsPermaLink = i.Guid.IsPermaLink
		}
		if i.Author != "" {
			item.Author = &Author{Name: i.Author}
		}
		if i.Enclosure != nil {
			item.Enclosure = &Enclosure{Url: i.Enclosure.Url, Length: i.Enclosure.Length, Type: i.Enclosure.Type}
		}
		if pubDate, err := time.Parse(time.RFC1123Z, i.PubDate); err == nil {
			item.Created = pubDate
		}
		for _, c := range i.Categories {
			item.Categories = append(item.Categories, c.Value)
		}
		if i.Source != nil {
			item.Source = &Link{Href: i.Source.Url}
		}
		feed.Items = append(feed.Items, item)
	}

	return feed
}

func (r *RssFeed) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	return unmarshalXML(d, start, r)
}

func (r *RssItem) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	return unmarshalXML(d, start, r)
}

var (
	_ XmlFeed         = (*Rss)(nil)
	_ xml.Unmarshaler = (*RssFeed)(nil)
	_ xml.Unmarshaler = (*RssItem)(nil)
)
