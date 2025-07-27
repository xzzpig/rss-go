package filter

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/rs/zerolog"
	"github.com/samber/lo"
	"github.com/xzzpig/rss-go/pkg/plugin"
	"github.com/xzzpig/rss-go/pkg/rss"
)

type MatchType string
type Action string
type ListMatch string
type Field string

const (
	MatchTypeEqual   MatchType = "equal"
	MatchTypeContain MatchType = "contain"
	MatchTypeRegex   MatchType = "regex"

	ActionInclude Action = "include"
	ActionExclude Action = "exclude"

	ListMatchAny ListMatch = "any"
	ListMatchAll ListMatch = "all"

	FieldTitle    Field = "title"
	FieldCategory Field = "category"
)

type FilterRule struct {
	Field     Field
	Action    Action
	MatchType MatchType
	Value     string
	ListMatch ListMatch
}

type FilterConfig struct {
	Rules         []FilterRule
	DefaultAction Action
}

var FilterPlugin = &plugin.RSSCommonPlugin{
	TransformersValue: []plugin.RSSFeedTransformerFactory{
		plugin.NewRSSCommonTransformerFactory(new(plugin.RSSCommonTransformerFactoryOptions).
			WithName("filter").
			WithConfigFunc(func(ctx context.Context) any {
				return &FilterConfig{
					DefaultAction: ActionInclude,
				}
			}).
			WithConfigValid(func(ctx context.Context, config any) error {
				filterConfig, ok := config.(*FilterConfig)
				if !ok {
					return fmt.Errorf("invalid config type, expected *FilterConfig")
				}
				if filterConfig.DefaultAction == "" {
					return fmt.Errorf("DefaultAction is required")
				}
				for i, rule := range filterConfig.Rules {
					if rule.Field == "" {
						return fmt.Errorf("rule %d: Field is required", i)
					}
					if rule.Action == "" {
						return fmt.Errorf("rule %d: Action is required", i)
					}
					if rule.MatchType == "" {
						return fmt.Errorf("rule %d: MatchType is required", i)
					}
					if rule.Value == "" {
						return fmt.Errorf("rule %d: Value is required", i)
					}
				}
				return nil
			}).
			WithTransformFunc(transformFilter),
		),
	},
}

func transformFilter(ctx context.Context, transformer *plugin.RSSCommonTransformer, data plugin.RSSFeedData, generator plugin.RSSFeedGenerator) (rss.Feed, error) {
	config, ok := transformer.Config().(*FilterConfig)
	if !ok {
		return rss.Feed{}, fmt.Errorf("invalid config type, expected *FilterConfig")
	}

	feed, err := generator.Generate(ctx, data)
	if err != nil {
		return rss.Feed{}, err
	}

	feed.Items = lo.Filter(feed.Items, func(item *rss.Item, _ int) bool {
		return shouldKeep(item, config, data.Logger)
	})

	return feed, nil
}

func shouldKeep(item *rss.Item, config *FilterConfig, logger *zerolog.Logger) bool {
	for _, rule := range config.Rules {
		match, err := checkMatch(item, &rule)
		if err != nil {
			logger.Error().Err(err).Any("rule", rule).Any("item", item).Msg("filter: error matching rule on item")
			continue
		}
		if match {
			return rule.Action == ActionInclude
		}
	}
	return config.DefaultAction == ActionInclude
}

func checkMatch(item *rss.Item, rule *FilterRule) (bool, error) {
	switch rule.Field {
	case FieldTitle:
		return matchString(item.Title, rule.Value, rule.MatchType)
	case FieldCategory:
		return matchStringArr(item.Categories, rule)
	}
	return false, fmt.Errorf("unknown field: %s", rule.Field)
}

func matchString(s, value string, matchType MatchType) (bool, error) {
	switch matchType {
	case MatchTypeEqual:
		return s == value, nil
	case MatchTypeContain:
		return strings.Contains(s, value), nil
	case MatchTypeRegex:
		return regexp.MatchString(value, s)
	}
	return false, fmt.Errorf("unknown match type: %s", matchType)
}

func matchStringArr(stringArr []string, rule *FilterRule) (bool, error) {
	if rule.ListMatch == ListMatchAll {
		// For a single Value, "all" implies that every category must match the rule.
		// This is a very strict and probably rare use case.
		if len(stringArr) == 0 {
			return false, nil // Or true, depending on interpretation of "all" on empty set. Let's say false.
		}
		for _, cat := range stringArr {
			match, err := matchString(cat, rule.Value, rule.MatchType)
			if err != nil {
				return false, err
			}
			if !match {
				return false, nil // One non-match fails the "all" condition
			}
		}
		return true, nil // All categories matched
	} else {
		// Default to "any"
		for _, cat := range stringArr {
			match, err := matchString(cat, rule.Value, rule.MatchType)
			if err != nil {
				return false, err
			}
			if match {
				return true, nil // Found one match, so "any" is satisfied
			}
		}
		return false, nil
	}
}
