package html

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/xzzpig/rss-go/pkg/plugin"
	"github.com/xzzpig/rss-go/pkg/rss"
)

type UpdateRule struct {
	Selector    string
	Attribute   string
	Regex       string
	Replacement string
}

type HtmlConfig struct {
	ExtractSelector string
	RemoveSelectors []string
	UpdateRules     []UpdateRule
}

var HtmlPlugin = &plugin.RSSCommonPlugin{
	TransformersValue: []plugin.RSSFeedTransformerFactory{
		plugin.NewRSSCommonTransformerFactory(new(plugin.RSSCommonTransformerFactoryOptions).
			WithName("transformer").
			WithConfigFunc(func(ctx context.Context) any {
				return &HtmlConfig{}
			}).
			WithTransformFunc(transformHtml),
		),
	},
}

func transformHtml(ctx context.Context, transformer *plugin.RSSCommonTransformer, data plugin.RSSFeedData, generator plugin.RSSFeedGenerator) (rss.Feed, error) {
	config, ok := transformer.Config().(*HtmlConfig)
	if !ok {
		return rss.Feed{}, fmt.Errorf("invalid config type, expected *HtmlConfig")
	}

	feed, err := generator.Generate(ctx, data)
	if err != nil {
		return rss.Feed{}, err
	}

	logger := data.Logger

	for _, item := range feed.Items {
		if item.Description == "" {
			continue
		}

		doc, err := goquery.NewDocumentFromReader(strings.NewReader(item.Description))
		if err != nil {
			logger.Error().Err(err).Str("item_id", item.Id).Msg("html: failed to parse description")
			continue
		}

		// Remove elements
		if len(config.RemoveSelectors) > 0 {
			for _, selector := range config.RemoveSelectors {
				doc.Find(selector).Remove()
			}
		}

		// Update elements
		if len(config.UpdateRules) > 0 {
			for _, rule := range config.UpdateRules {
				re, err := regexp.Compile(rule.Regex)
				if err != nil {
					logger.Error().Err(err).Any("rule", rule).Msg("html: failed to compile regex")
					continue
				}

				doc.Find(rule.Selector).Each(func(i int, s *goquery.Selection) {
					if rule.Attribute != "" {
						if val, ok := s.Attr(rule.Attribute); ok {
							newVal := re.ReplaceAllString(val, rule.Replacement)
							logger.Debug().Str("old_value", val).Str("new_value", newVal).Str("attr", rule.Attribute).Msg("html: updating attribute")
							s.SetAttr(rule.Attribute, newVal)
						}
					} else {
						if html, err := s.Html(); err == nil {
							newHtml := re.ReplaceAllString(html, rule.Replacement)
							s.SetHtml(newHtml)
						}
					}
				})
			}
		}

		// Extract content
		var newDescription string
		if config.ExtractSelector != "" {
			doc.Find(config.ExtractSelector).Each(func(i int, s *goquery.Selection) {
				html, _ := s.Html()
				newDescription += html
			})
		} else {
			// If no extract selector, use the (potentially modified) body
			newDescription, err = doc.Find("body").Html()
			if err != nil {
				logger.Error().Err(err).Str("item_id", item.Id).Msg("html: failed to get html from body")
				continue
			}
		}
		item.Description = newDescription
	}

	return feed, nil
}
