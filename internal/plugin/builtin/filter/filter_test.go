package filter

import (
	"testing"

	"github.com/rs/zerolog"
	"github.com/xzzpig/rss-go/pkg/rss"
)

func TestMatchString(t *testing.T) {
	testCases := []struct {
		name      string
		s         string
		value     string
		matchType MatchType
		expected  bool
	}{
		{"Equal_Match", "hello", "hello", MatchTypeEqual, true},
		{"Equal_NoMatch", "hello", "world", MatchTypeEqual, false},
		{"Contain_Match", "hello world", "world", MatchTypeContain, true},
		{"Contain_NoMatch", "hello world", "test", MatchTypeContain, false},
		{"Regex_Match", "hello123world", `\d+`, MatchTypeRegex, true},
		{"Regex_NoMatch", "helloworld", `\d+`, MatchTypeRegex, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := matchString(tc.s, tc.value, tc.matchType)
			if err != nil {
				t.Fatalf("expected no error, but got %v", err)
			}
			if result != tc.expected {
				t.Errorf("expected %v, but got %v", tc.expected, result)
			}
		})
	}
}

func TestMatchStringArr(t *testing.T) {
	testCases := []struct {
		name     string
		arr      []string
		rule     *FilterRule
		expected bool
	}{
		{"Any_Match", []string{"a", "b", "c"}, &FilterRule{Value: "b", MatchType: MatchTypeEqual, ListMatch: ListMatchAny}, true},
		{"Any_NoMatch", []string{"a", "b", "c"}, &FilterRule{Value: "d", MatchType: MatchTypeEqual, ListMatch: ListMatchAny}, false},
		{"All_Match", []string{"ab", "cb", "db"}, &FilterRule{Value: "b", MatchType: MatchTypeContain, ListMatch: ListMatchAll}, true},
		{"All_NoMatch", []string{"ab", "c", "db"}, &FilterRule{Value: "b", MatchType: MatchTypeContain, ListMatch: ListMatchAll}, false},
		{"All_EmptyArr", []string{}, &FilterRule{Value: "b", MatchType: MatchTypeContain, ListMatch: ListMatchAll}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := matchStringArr(tc.arr, tc.rule)
			if err != nil {
				t.Fatalf("expected no error, but got %v", err)
			}
			if result != tc.expected {
				t.Errorf("expected %v, but got %v", tc.expected, result)
			}
		})
	}
}

func TestShouldKeep(t *testing.T) {
	logger := zerolog.Nop()
	item1 := &rss.Item{Title: "tech news", Categories: []string{"tech", "go"}}
	item2 := &rss.Item{Title: "sports daily", Categories: []string{"sports"}}
	item3 := &rss.Item{Title: "go programming", Categories: []string{"tech", "programming"}}

	testCases := []struct {
		name     string
		item     *rss.Item
		config   *FilterConfig
		expected bool
	}{
		{
			name: "Include_Title_Match",
			item: item1,
			config: &FilterConfig{
				Rules: []FilterRule{
					{Field: FieldTitle, Action: ActionInclude, MatchType: MatchTypeContain, Value: "tech"},
				},
				DefaultAction: ActionExclude,
			},
			expected: true,
		},
		{
			name: "Exclude_Title_Match",
			item: item1,
			config: &FilterConfig{
				Rules: []FilterRule{
					{Field: FieldTitle, Action: ActionExclude, MatchType: MatchTypeContain, Value: "news"},
				},
				DefaultAction: ActionInclude,
			},
			expected: false,
		},
		{
			name: "Include_Category_Match",
			item: item2,
			config: &FilterConfig{
				Rules: []FilterRule{
					{Field: FieldCategory, Action: ActionInclude, MatchType: MatchTypeEqual, Value: "sports", ListMatch: ListMatchAny},
				},
				DefaultAction: ActionExclude,
			},
			expected: true,
		},
		{
			name: "NoMatch_DefaultInclude",
			item: item2,
			config: &FilterConfig{
				Rules: []FilterRule{
					{Field: FieldTitle, Action: ActionInclude, MatchType: MatchTypeEqual, Value: "random"},
				},
				DefaultAction: ActionInclude,
			},
			expected: true,
		},
		{
			name: "NoMatch_DefaultExclude",
			item: item3,
			config: &FilterConfig{
				Rules: []FilterRule{
					{Field: FieldTitle, Action: ActionInclude, MatchType: MatchTypeEqual, Value: "random"},
				},
				DefaultAction: ActionExclude,
			},
			expected: false,
		},
		{
			name: "MultipleRules_FirstRuleWins",
			item: item3,
			config: &FilterConfig{
				Rules: []FilterRule{
					{Field: FieldTitle, Action: ActionInclude, MatchType: MatchTypeContain, Value: "go"},
					{Field: FieldCategory, Action: ActionExclude, MatchType: MatchTypeEqual, Value: "tech", ListMatch: ListMatchAny},
				},
				DefaultAction: ActionInclude,
			},
			expected: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := shouldKeep(tc.item, tc.config, &logger)
			if result != tc.expected {
				t.Errorf("expected %v, but got %v", tc.expected, result)
			}
		})
	}
}
