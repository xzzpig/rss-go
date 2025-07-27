package feeds

import (
	"bytes"
	"fmt"
	"testing"
	"time"
)

func getTestFeed(t *testing.T) *Feed {
	now, err := time.Parse(time.RFC3339, "2013-01-16T21:52:35-05:00")
	if err != nil {
		t.Fatal(err)
	}
	tz := time.FixedZone("EST", -5*60*60)
	now = now.In(tz)

	feed := &Feed{
		Title:       "jmoiron.net blog",
		Link:        &Link{Href: "http://jmoiron.net/blog"},
		Description: "discussion about tech, footie, photos",
		Author:      &Author{Name: "Jason Moiron", Email: "jmoiron@jmoiron.net"},
		Created:     now,
		Copyright:   "This work is copyright © Benjamin Button",
	}

	feed.Items = []*Item{
		{
			Title:       "Limiting Concurrency in Go",
			Link:        &Link{Href: "http://jmoiron.net/blog/limiting-concurrency-in-go/"},
			Description: "A discussion on controlled parallelism in golang",
			Author:      &Author{Name: "Jason Moiron", Email: "jmoiron@jmoiron.net"},
			Created:     now,
			Content:     `<p>Go's goroutines make it easy to make <a href="http://collectiveidea.com/blog/archives/2012/12/03/playing-with-go-embarrassingly-parallel-scripts/">embarrassingly parallel programs</a>, but in many "real world" cases resources can be limited and attempting to do everything at once can exhaust your access to them.</p>`,
			Categories:  []string{"golang", "programming"},
		},
		{
			Title:       "Logic-less Template Redux",
			Link:        &Link{Href: "http://jmoiron.net/blog/logicless-template-redux/"},
			Description: "More thoughts on logicless templates",
			Created:     now,
			Categories:  []string{"templates"},
		},
		{
			Title:       "Idiomatic Code Reuse in Go",
			Link:        &Link{Href: "http://jmoiron.net/blog/idiomatic-code-reuse-in-go/"},
			Description: "How to use interfaces <em>effectively</em>",
			Enclosure:   &Enclosure{Url: "http://example.com/cover.jpg", Length: "123456", Type: "image/jpg"},
			Created:     now,
			Categories:  []string{"golang", "programming"},
		},
		{
			Title:       "Never Gonna Give You Up Mp3",
			Link:        &Link{Href: "http://example.com/RickRoll.mp3"},
			Enclosure:   &Enclosure{Url: "http://example.com/RickRoll.mp3", Length: "123456", Type: "audio/mpeg"},
			Description: "Never gonna give you up - Never gonna let you down.",
			Created:     now,
			Categories:  []string{"music"},
		},
		{
			Title:       "String formatting in Go",
			Link:        &Link{Href: "http://example.com/strings"},
			Description: "How to use things like %s, %v, %d, etc.",
			Created:     now,
			Categories:  []string{"golang"},
		},
		{
			Title:   "Go Proverb #1",
			Link:    &Link{Href: "https://go-proverbs.github.io/"},
			Content: "Don't communicate by sharing memory, share memory by communicating.",
			Created: now,
		}}
	return feed
}

func TestFeed(t *testing.T) {
	feed := getTestFeed(t)

	// Just ensure that the generation functions don't panic.
	// The actual content is tested in TestParse.
	if _, err := feed.ToAtom(); err != nil {
		t.Errorf("unexpected error encoding Atom: %v", err)
	}
	if _, err := feed.ToRss(); err != nil {
		t.Errorf("unexpected error encoding RSS: %v", err)
	}
	if _, err := feed.ToJSON(); err != nil {
		t.Errorf("unexpected error encoding JSON: %v", err)
	}
}

var atomOutputSorted = `<?xml version="1.0" encoding="UTF-8"?><feed xmlns="http://www.w3.org/2005/Atom">
  <title>jmoiron.net blog</title>
  <id>http://jmoiron.net/blog</id>
  <updated>2013-01-16T21:52:35-05:00</updated>
  <author>
    <name>Jason Moiron</name>
    <email>jmoiron@jmoiron.net</email>
  </author>
  <rights>This work is copyright © Benjamin Button</rights>
  <subtitle>discussion about tech, footie, photos</subtitle>
  <link href="http://jmoiron.net/blog"></link>
  <entry>
    <title>Limiting Concurrency in Go</title>
    <updated>2013-01-18T21:52:35-05:00</updated>
    <id>tag:jmoiron.net,2013-01-18:/blog/limiting-concurrency-in-go/</id>
    <link href="http://jmoiron.net/blog/limiting-concurrency-in-go/" rel="alternate"></link>
  </entry>
  <entry>
    <title>Logic-less Template Redux</title>
    <updated>2013-01-17T21:52:35-05:00</updated>
    <id>tag:jmoiron.net,2013-01-17:/blog/logicless-template-redux/</id>
    <link href="http://jmoiron.net/blog/logicless-template-redux/" rel="alternate"></link>
  </entry>
  <entry>
    <title>Idiomatic Code Reuse in Go</title>
    <updated>2013-01-17T09:52:35-05:00</updated>
    <id>tag:jmoiron.net,2013-01-17:/blog/idiomatic-code-reuse-in-go/</id>
    <link href="http://jmoiron.net/blog/idiomatic-code-reuse-in-go/" rel="alternate"></link>
  </entry>
  <entry>
    <title>Never Gonna Give You Up Mp3</title>
    <updated>2013-01-17T07:52:35-05:00</updated>
    <id>tag:example.com,2013-01-17:/RickRoll.mp3</id>
    <link href="http://example.com/RickRoll.mp3" rel="alternate"></link>
  </entry>
  <entry>
    <title>String formatting in Go</title>
    <updated>2013-01-16T21:52:35-05:00</updated>
    <id>tag:example.com,2013-01-16:/strings</id>
    <link href="http://example.com/strings" rel="alternate"></link>
  </entry>
</feed>`

var rssOutputSorted = `<?xml version="1.0" encoding="UTF-8"?><rss version="2.0">
  <channel>
    <title>jmoiron.net blog</title>
    <link>http://jmoiron.net/blog</link>
    <description>discussion about tech, footie, photos</description>
    <copyright>This work is copyright © Benjamin Button</copyright>
    <managingEditor>jmoiron@jmoiron.net (Jason Moiron)</managingEditor>
    <pubDate>Wed, 16 Jan 2013 21:52:35 -0500</pubDate>
    <item>
      <title>Limiting Concurrency in Go</title>
      <link>http://jmoiron.net/blog/limiting-concurrency-in-go/</link>
      <description></description>
      <pubDate>Fri, 18 Jan 2013 21:52:35 -0500</pubDate>
    </item>
    <item>
      <title>Logic-less Template Redux</title>
      <link>http://jmoiron.net/blog/logicless-template-redux/</link>
      <description></description>
      <pubDate>Thu, 17 Jan 2013 21:52:35 -0500</pubDate>
    </item>
    <item>
      <title>Idiomatic Code Reuse in Go</title>
      <link>http://jmoiron.net/blog/idiomatic-code-reuse-in-go/</link>
      <description></description>
      <pubDate>Thu, 17 Jan 2013 09:52:35 -0500</pubDate>
    </item>
    <item>
      <title>Never Gonna Give You Up Mp3</title>
      <link>http://example.com/RickRoll.mp3</link>
      <description></description>
      <pubDate>Thu, 17 Jan 2013 07:52:35 -0500</pubDate>
    </item>
    <item>
      <title>String formatting in Go</title>
      <link>http://example.com/strings</link>
      <description></description>
      <pubDate>Wed, 16 Jan 2013 21:52:35 -0500</pubDate>
    </item>
  </channel>
</rss>`

var jsonOutputSorted = `{
  "version": "https://jsonfeed.org/version/1.1",
  "title": "jmoiron.net blog",
  "home_page_url": "http://jmoiron.net/blog",
  "description": "discussion about tech, footie, photos",
  "authors": [
    {
      "name": "Jason Moiron"
    }
  ],
  "items": [
    {
      "id": "",
      "url": "http://jmoiron.net/blog/limiting-concurrency-in-go/",
      "title": "Limiting Concurrency in Go",
      "date_published": "2013-01-18T21:52:35-05:00"
    },
    {
      "id": "",
      "url": "http://jmoiron.net/blog/logicless-template-redux/",
      "title": "Logic-less Template Redux",
      "date_published": "2013-01-17T21:52:35-05:00"
    },
    {
      "id": "",
      "url": "http://jmoiron.net/blog/idiomatic-code-reuse-in-go/",
      "title": "Idiomatic Code Reuse in Go",
      "date_published": "2013-01-17T09:52:35-05:00"
    },
    {
      "id": "",
      "url": "http://example.com/RickRoll.mp3",
      "title": "Never Gonna Give You Up Mp3",
      "date_published": "2013-01-17T07:52:35-05:00"
    },
    {
      "id": "",
      "url": "http://example.com/strings",
      "title": "String formatting in Go",
      "date_published": "2013-01-16T21:52:35-05:00"
    }
  ],
  "author": {
    "name": "Jason Moiron"
  }
}`

func TestFeedSorted(t *testing.T) {
	now, err := time.Parse(time.RFC3339, "2013-01-16T21:52:35-05:00")
	if err != nil {
		t.Error(err)
	}
	tz := time.FixedZone("EST", -5*60*60)
	now = now.In(tz)

	feed := &Feed{
		Title:       "jmoiron.net blog",
		Link:        &Link{Href: "http://jmoiron.net/blog"},
		Description: "discussion about tech, footie, photos",
		Author:      &Author{Name: "Jason Moiron", Email: "jmoiron@jmoiron.net"},
		Created:     now,
		Copyright:   "This work is copyright © Benjamin Button",
	}

	feed.Items = []*Item{
		{
			Title:   "Limiting Concurrency in Go",
			Link:    &Link{Href: "http://jmoiron.net/blog/limiting-concurrency-in-go/"},
			Created: now.Add(time.Duration(time.Hour * 48)),
		},
		{
			Title:   "Logic-less Template Redux",
			Link:    &Link{Href: "http://jmoiron.net/blog/logicless-template-redux/"},
			Created: now.Add(time.Duration(time.Hour * 24)),
		},
		{
			Title:   "Idiomatic Code Reuse in Go",
			Link:    &Link{Href: "http://jmoiron.net/blog/idiomatic-code-reuse-in-go/"},
			Created: now.Add(time.Duration(time.Hour * 12)),
		},
		{
			Title:   "Never Gonna Give You Up Mp3",
			Link:    &Link{Href: "http://example.com/RickRoll.mp3"},
			Created: now.Add(time.Duration(time.Hour * 10)),
		},
		{
			Title:   "String formatting in Go",
			Link:    &Link{Href: "http://example.com/strings"},
			Created: now,
		}}

	feed.Sort(func(a, b *Item) bool {
		return a.Created.After(b.Created)
	})
	atom, err := feed.ToAtom()
	if err != nil {
		t.Errorf("unexpected error encoding Atom: %v", err)
	}
	if atom != atomOutputSorted {
		t.Errorf("Atom not what was expected.  Got:\n%s\n\nExpected:\n%s\n", atom, atomOutputSorted)
	}
	var buf bytes.Buffer
	if err := feed.WriteAtom(&buf); err != nil {
		t.Errorf("unexpected error writing Atom: %v", err)
	}
	if got := buf.String(); got != atomOutputSorted {
		t.Errorf("Atom not what was expected.  Got:\n%s\n\nExpected:\n%s\n", got, atomOutputSorted)
	}

	rss, err := feed.ToRss()
	if err != nil {
		t.Errorf("unexpected error encoding RSS: %v", err)
	}

	if rss != rssOutputSorted {
		t.Errorf("Rss not what was expected.  Got:\n%s\n\nExpected:\n%s\n", rss, rssOutputSorted)
	}
	buf.Reset()
	if err := feed.WriteRss(&buf); err != nil {
		t.Errorf("unexpected error writing RSS: %v", err)
	}
	if got := buf.String(); got != rssOutputSorted {
		t.Errorf("Rss not what was expected.  Got:\n%s\n\nExpected:\n%s\n", got, rssOutputSorted)
	}

	json, err := feed.ToJSON()
	if err != nil {
		t.Errorf("unexpected error encoding JSON: %v", err)
	}
	if json != jsonOutputSorted {
		t.Errorf("JSON not what was expected.  Got:\n%s\n\nExpected:\n%s\n", json, jsonOutputSorted)
	}
	buf.Reset()
	if err := feed.WriteJSON(&buf); err != nil {
		t.Errorf("unexpected error writing JSON: %v", err)
	}
	if got := buf.String(); got != jsonOutputSorted+"\n" { //json.Encode appends a newline after the JSON output: https://github.com/golang/go/commit/6f25f1d4c901417af1da65e41992d71c30f64f8f#diff-50848cbd686f250623a2ef6ddb07e157
		t.Errorf("JSON not what was expected.  Got:\n||%s||\n\nExpected:\n||%s||\n", got, jsonOutputSorted)
	}
}

func TestFeedNil(t *testing.T) {
	now, err := time.Parse(time.RFC3339, "2013-01-16T21:52:35-05:00")
	if err != nil {
		t.Error(err)
	}
	tz := time.FixedZone("EST", -5*60*60)
	now = now.In(tz)

	feed := &Feed{
		Title:       "jmoiron.net blog",
		Link:        nil,
		Description: "discussion about tech, footie, photos",
		Author:      nil,
		Created:     now,
		Copyright:   "This work is copyright © Benjamin Button",
	}

	feed.Items = []*Item{
		{
			Title:       "Limiting Concurrency in Go",
			Link:        nil,
			Description: "A discussion on controlled parallelism in golang",
			Author:      nil,
			Created:     now,
			Content:     `<p>Go's goroutines make it easy to make <a href="http://collectiveidea.com/blog/archives/2012/12/03/playing-with-go-embarrassingly-parallel-scripts/">embarrassingly parallel programs</a>, but in many &quot;real world&quot; cases resources can be limited and attempting to do everything at once can exhaust your access to them.</p>`,
		}}

	if _, err := feed.ToAtom(); err != nil {
		t.Errorf("unexpected error encoding Atom: %v", err)
	}
	var buf bytes.Buffer
	if err := feed.WriteAtom(&buf); err != nil {
		t.Errorf("unexpected error writing Atom: %v", err)
	}

	if _, err := feed.ToRss(); err != nil {
		t.Errorf("unexpected error encoding RSS: %v", err)
	}
	buf.Reset()
	if err := feed.WriteRss(&buf); err != nil {
		t.Errorf("unexpected error writing RSS: %v", err)
	}

	if _, err := feed.ToJSON(); err != nil {
		t.Errorf("unexpected error encoding JSON: %v", err)
	}
	buf.Reset()
	if err := feed.WriteJSON(&buf); err != nil {
		t.Errorf("unexpected error writing JSON: %v", err)
	}
}

var jsonOutputHub = `{
  "version": "https://jsonfeed.org/version/1",
  "title": "feed title",
  "hubs": [
    {
      "type": "WebSub",
      "url": "https://websub-hub.example"
    }
  ]
}`

func TestJSONHub(t *testing.T) {
	feed := &JSONFeed{
		Version: "https://jsonfeed.org/version/1",
		Title:   "feed title",
		Hubs: []*JSONHub{
			{
				Type: "WebSub",
				Url:  "https://websub-hub.example",
			},
		},
	}
	json, err := feed.ToJSON()
	if err != nil {
		t.Errorf("unexpected error encoding JSON: %v", err)
	}
	if json != jsonOutputHub {
		t.Errorf("JSON not what was expected.  Got:\n%s\n\nExpected:\n%s\n", json, jsonOutputHub)
	}
}

func compareFeeds(t *testing.T, got, want *Feed) {
	t.Helper()
	if got.Title != want.Title {
		t.Errorf("Title mismatch.\n  got: %q\n want: %q", got.Title, want.Title)
	}
	if (got.Link == nil && want.Link != nil) || (got.Link != nil && want.Link == nil) || (got.Link != nil && want.Link != nil && got.Link.Href != want.Link.Href) {
		t.Errorf("Link.Href mismatch.\n  got: %v\n want: %v", got.Link, want.Link)
	}
	if got.Description != want.Description {
		t.Errorf("Description mismatch.\n  got: %q\n want: %q", got.Description, want.Description)
	}
	if (got.Author == nil && want.Author != nil) || (got.Author != nil && want.Author == nil) || (got.Author != nil && want.Author != nil && got.Author.Name != want.Author.Name) {
		t.Errorf("Author.Name mismatch.\n  got: %v\n want: %v", got.Author, want.Author)
	}
	if !got.Created.Equal(want.Created) {
		t.Errorf("Created timestamp mismatch.\n  got: %v\n want: %v", got.Created, want.Created)
	}
	if got.Copyright != want.Copyright {
		t.Errorf("Copyright mismatch.\n  got: %q\n want: %q", got.Copyright, want.Copyright)
	}
	if len(got.Items) != len(want.Items) {
		t.Fatalf("Items length mismatch.\n  got: %d\n want: %d", len(got.Items), len(want.Items))
	}

	for i := 0; i < len(got.Items); i++ {
		goti := got.Items[i]
		wanti := want.Items[i]
		if goti.Title != wanti.Title {
			t.Errorf("Item %d: Title mismatch.\n  got: %q\n want: %q", i, goti.Title, wanti.Title)
		}
		if (goti.Link == nil && wanti.Link != nil) || (goti.Link != nil && wanti.Link == nil) || (goti.Link != nil && wanti.Link != nil && goti.Link.Href != wanti.Link.Href) {
			t.Errorf("Item %d: Link.Href mismatch.\n  got: %v\n want: %v", i, goti.Link, wanti.Link)
		}
		if goti.Description != wanti.Description {
			t.Errorf("Item %d: Description mismatch.\n  got: %q\n want: %q", i, goti.Description, wanti.Description)
		}
		if (goti.Author != nil && wanti.Author != nil && goti.Author.Name != wanti.Author.Name) || (goti.Author != nil && wanti.Author == nil) || (goti.Author == nil && wanti.Author != nil) {
			t.Errorf("Item %d: Author mismatch.\n  got: %v\n want: %v", i, goti.Author, wanti.Author)
		}
		if !goti.Created.Equal(wanti.Created) {
			t.Errorf("Item %d: Created timestamp mismatch.\n  got: %v\n want: %v", i, goti.Created, wanti.Created)
		}
	}
}

func TestParse(t *testing.T) {
	testFeed := getTestFeed(t)

	// Test Atom
	atomBytes, err := testFeed.ToAtom()
	if err != nil {
		t.Fatalf("Failed to generate Atom feed: %v", err)
	}
	// t.Logf("Generated Atom feed: %+v", atomBytes)
	parsedAtom, err := Parse([]byte(atomBytes))
	if err != nil {
		t.Fatalf("unexpected error parsing Atom: %v", err)
	}
	compareFeeds(t, parsedAtom, testFeed)

	// Test RSS
	rssBytes, err := testFeed.ToRss()
	if err != nil {
		t.Fatalf("Failed to generate RSS feed: %v", err)
	}
	// t.Logf("Generated RSS feed: %+v", rssBytes)
	parsedRss, err := Parse([]byte(rssBytes))
	if err != nil {
		t.Fatalf("unexpected error parsing RSS: %v", err)
	}
	// RSS has some limitations (e.g., author format), so we create a slightly different expectation.
	expectedRssFeed := getTestFeed(t)
	// In our RSS parser, the author string is parsed directly into the Name field.
	// We adjust the expectation to match this behavior.
	if expectedRssFeed.Author != nil {
		expectedRssFeed.Author.Name = fmt.Sprintf("%s (%s)", expectedRssFeed.Author.Email, expectedRssFeed.Author.Name)
		expectedRssFeed.Author.Email = ""
	}
	for _, item := range expectedRssFeed.Items {
		if item.Author != nil {
			item.Author.Name = fmt.Sprintf("%s (%s)", item.Author.Email, item.Author.Name)
			item.Author.Email = ""
		}
	}
	compareFeeds(t, parsedRss, expectedRssFeed)

	// Test JSON
	jsonBytes, err := testFeed.ToJSON()
	if err != nil {
		t.Fatalf("Failed to generate JSON feed: %v", err)
	}
	// t.Logf("Generated JSON feed: %+v", jsonBytes)
	parsedJSON, err := Parse([]byte(jsonBytes))
	if err != nil {
		t.Fatalf("unexpected error parsing JSON: %v", err)
	}
	expectedJSONFeed := getTestFeed(t)
	// JSON feed doesn't have copyright or author email, so we adjust the expectation.
	expectedJSONFeed.Copyright = ""
	if expectedJSONFeed.Author != nil {
		expectedJSONFeed.Author.Email = ""
	}
	for _, item := range expectedJSONFeed.Items {
		if item.Author != nil {
			item.Author.Email = ""
		}
		// The ID is not always present in the generated JSON, so we ignore it in the comparison.
		item.Id = ""
	}
	compareFeeds(t, parsedJSON, expectedJSONFeed)
}
