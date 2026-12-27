package text

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

const maxInput = 1_000_000

// watch crashes the test when one input takes longer than a second. Without it,
// Go passes over an input that never ends.
func watch() (stop func() bool) {
	return time.AfterFunc(time.Second, func() { panic("one input took longer than 1 second") }).Stop
}

func FuzzPage(f *testing.F) {
	for _, page := range []string{
		"", "<", "<<<<", "</", "<!", "<!-", "<!--", "<!-->", "<!-- a -- > --><p>b", "<p", "<p>a</p>", "<b x='>'>a</b>", `<b x="`,
		"<script>a</script>b", "<script>a</SCRIPT >b", "<script>a</scripts>", "<style><title></style></title>", "<noscript>a",
		"<template>a<template>b</template>c</template>d", "<template><script></template></script>a</template>b", "<template>",
		"<svg/>a", "<svg><title/><g/></svg>a", "<svg><![CDATA[</svg>]]></svg>a", "<svg a=b/>c</svg>", "</svg></template>",
		"&amp;lt;", "&lt", "&#8217;", "&#x110000;", "&#xd800;", "&#0;", "&", "&#99999999999999999999;", "&nGt;", "&NotEqualTilde;",
		"a\u200b \u00a0\u2028b", "\xff\xfe<p>\xc3", "\u2018\u201c", "<K\u212a>a", "<!doctype html><html><body>a",
	} {
		f.Add([]byte(page))
		f.Add([]byte("<template>" + page + "</template>" + page))
	}
	f.Fuzz(func(t *testing.T, page []byte) {
		if len(page) > maxInput {
			t.Skip("it is longer than the limit")
		}
		defer watch()()
		got := Read(page)
		if !utf8.ValidString(got) || Plain(got) != got {
			t.Errorf("%q: the text is not in its plain form: %q", page, got)
		}
	})
}

// plainWords keeps only what HTML gives no meaning to.
func plainWords(t *testing.T, text string) string {
	if len(text) > maxInput-100 {
		t.Skip("it is longer than the limit")
	}
	words := strings.Map(func(r rune) rune {
		if r == ' ' || r == '-' || 'A' <= r && r <= 'Z' || 'a' <= r && r <= 'z' || '0' <= r && r <= '9' {
			return r
		}
		return -1
	}, text)
	if Plain(words) == "" {
		t.Skip("there are no words")
	}
	return words
}

var sentences = []string{"To enable the KMS key use EnableKey", "30 days", "a", "restore-db", "--force", "  two  words ", "-", "script", "A template"}

func FuzzSeen(f *testing.F) {
	for _, sentence := range sentences {
		f.Add(sentence)
	}
	f.Fuzz(func(t *testing.T, input string) {
		sentence := plainWords(t, input)
		defer watch()()
		if !Has(Read([]byte("<p>"+sentence+"</p>")), sentence) {
			t.Errorf("%q was not found", sentence)
		}
	})
}

// unseen has every place that no reader sees. The sentence takes the place of
// the sign @.
var unseen = []string{
	"<!--@-->", "<!-- > @ -->", "<script>@</script>", "<style>@</style>", "<noscript>@</noscript>", "<title>@</title>",
	"<svg>@</svg>", "<svg><text>@</text></svg>", "<template>@</template>",
	"<SCRIPT type='x'>@</Script >", "<svg width=1/>@</svg>", "<template/>@</template>",
	"<!--@", "<script>@", "<style>@", "<noscript>@", "<title>@", "<svg>@", "<template>@",
	"<template>a<template>b</template>@</template>", "<svg><svg></svg>@</svg>",
	"<template><!-- </template> -->@</template>", "<template><script></template></script>@</template>",
	"<template><style></template></style>@</template>", "<template><noscript></template></noscript>@</template>",
	"<template><title></template></title>@</template>", "<template><b x='</template>'>@</template>",
	"<svg><!-- </svg> -->@</svg>", "<svg><script></svg></script>@</svg>", "<svg><style></svg></style>@</svg>",
	"<svg><![CDATA[></svg>]]>@</svg>", "<svg></template>@</svg>", "<template></svg>@</template>",
	"<iframe>@</iframe>", "<noembed>@</noembed>", "<noframes>@</noframes>", "<iframe>@", "</ @>", "</ @",
}

func FuzzUnseen(f *testing.F) {
	for i := range unseen {
		f.Add(uint8(i), sentences[i%len(sentences)])
	}
	f.Fuzz(func(t *testing.T, place uint8, input string) {
		sentence := plainWords(t, input)
		defer watch()()
		// The signs around it are none of a sentence, and show that the rest counts.
		page := "<p>(</p>" + strings.Replace(unseen[int(place)%len(unseen)], "@", sentence, 1) + "<p>)</p>"
		got := Read([]byte(page))
		if Has(got, sentence) || !Has(got, "(") {
			t.Errorf("%q gives %q", page, got)
		}
	})
}
