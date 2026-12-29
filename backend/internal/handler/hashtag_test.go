package handler

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestExtractHashtags(t *testing.T) {
	tests := []struct {
		name, text string
		want       []string
	}{
		{"basic", "Exam tips #CSIE #midterm", []string{"csie", "midterm"}},
		{"chinese", "大家加油 #期中考！#花蓮美食", []string{"期中考", "花蓮美食"}},
		{"start of text and punctuation", "#first, (#second) #third.", []string{"first", "second", "third"}},
		{"case-insensitive duplicates", "#Hualien #hualien #HUALIEN", []string{"hualien"}},
		{"markdown heading is not a tag", "# Heading\n## Sub", []string{}},
		{"not mid-word, url or entity", "email#x example.com/page#top &#39; ##double", []string{}},
		{"numbers alone are not tags", "#1 #2026 #2026exam", []string{"2026exam"}},
		{"underscores", "#data_structures", []string{"data_structures"}},
		{"code is ignored", "use `#include` and\n```\n#define X\n```\nbut #real", []string{"real"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := extractHashtags(tc.text); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("extractHashtags(%q) = %q, want %q", tc.text, got, tc.want)
			}
		})
	}
}

func TestExtractHashtagsLimits(t *testing.T) {
	long := "#" + strings.Repeat("a", maxTagLen+1)
	if got := extractHashtags(long + " #ok"); !reflect.DeepEqual(got, []string{"ok"}) {
		t.Errorf("over-long tag should be skipped: %q", got)
	}
	var b strings.Builder
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&b, "#tag%d ", i)
	}
	if got := extractHashtags(b.String()); len(got) != maxTagsPerPost || got[0] != "tag0" {
		t.Errorf("want the first %d tags, got %d", maxTagsPerPost, len(got))
	}
}

func TestNormalizeTag(t *testing.T) {
	for in, want := range map[string]string{"#Hualien": "hualien", " 期中考 ": "期中考", "csie": "csie"} {
		if got := normalizeTag(in); got != want {
			t.Errorf("normalizeTag(%q) = %q, want %q", in, got, want)
		}
	}
}
