package text

import (
	"strings"
	"testing"
)

// checkTexts compares the text of each page with what a reader sees.
func checkTexts(t *testing.T, pages map[string]string) {
	t.Helper()
	for page, want := range pages {
		if got := Read([]byte(page)); got != want {
			t.Errorf("%.100q: got %q, want %q", page, got, want)
		}
	}
}

func TestWhatNoReaderSeesIsLeftOut(t *testing.T) {
	checkTexts(t, map[string]string{
		"":                                 "",
		"a<!-- no -->b":                    "ab",
		"a<!-- > -->b":                     "ab",
		"a<!-- <p> -- > --!> no -->b":      "ab",
		"a<!---->b":                        "ab",
		"a<!-->b":                          "ab",
		"a<!--->b":                         "ab",
		"a<!-- no":                         "a",
		"a<script>no</script>b":            "ab",
		"a<SCRIPT src='x'>no</Script>b":    "ab",
		"a<style>no</style>b":              "ab",
		"a<title>no</title>b":              "ab",
		"a<noscript><p>no</p></noscript>b": "ab",
		"a<script>'</script>'no</script>b": "a'no b", // the first closing tag ends it, and the second one is a tag like any other
		"a<script><!-- </script>b":         "ab",
		"a<script>no</scripts></script >b": "ab",
		"a<script>no</script x='>'>b":      "ab",
		"a<script>no":                      "a",
		"a<script>no</script":              "a",
		"a<script>no</script b":            "a",
		"a<style>no<script></style>b":      "ab",
		"a<template>no</template>b":        "ab",
		"a <s>no</s> b":                    "a b", // the vendor took it back
		"a <DEL cite=x>no</DEL> b":         "a b",
		"a <strike>no <b>no</b></strike>b": "a b",
		"a<s>no<s>no</s>no</s>b":           "ab",
		"a<s/>no</s>b":                     "ab",
		"a<s>no":                           "a",
		"a<template>no<template>no</template>no</template>b":    "ab",
		"a<template>no<template>no</template>no":                "a",
		"a<svg><text>no</text></svg>b":                          "ab",
		"a<svg>no<svg>no</svg>no</svg>b":                        "ab",
		"a<svg/>b":                                              "ab",
		"a<svg width='1' />b":                                   "ab",
		"a<svg width=1/>no</svg>b":                              "ab", // the slash belongs to the value
		"a<svg>no<svg/>no</svg>b":                               "ab",
		"a<template/>no</template>b":                            "ab", // only svg can close itself
		"a<script/>no</script>b":                                "ab",
		"a<template>no<svg>no</template>b":                      "ab", // the other name does not count
		"a<template>no</svg>no</template>b":                     "ab",
		"a<svg>no<template>no</svg>b":                           "ab",
		"a<svg>no":                                              "a",
		"a<p hidden>b</p><p style='display:none'>c</p>":         "a b c", // cannot be told apart
		"a<scripted>b</scripted>":                               "a b",
		"a</script>b</template>c</svg>d":                        "a b c d",
		"a<iframe>no</iframe>b":                                 "ab",
		"a<IFRAME src='x'><p>no</p></Iframe >b":                 "ab",
		"a<noembed>no</noembed>b":                               "ab",
		"a<noframes><p>no</p></noframes>b":                      "ab",
		"a<iframe>no<!-- </iframe>b":                            "ab", // nothing in it is a comment
		"a<iframe>no":                                           "a",
		"a<template><iframe></template></iframe>no</template>b": "ab",
	})
}

// The end of a tag that has no name is a comment for a browser, up to the next >.
func TestAnEndWithoutANameIsAComment(t *testing.T) {
	checkTexts(t, map[string]string{
		"a</>b":                          "ab",
		"a</ p>b":                        "ab",
		"a</1 no>b":                      "ab",
		"a</é no>b":                      "ab",
		"a</ no '>' b":                   "a' b", // a quote mark hides nothing in it
		"a</ no":                         "a",
		"a</":                            "a</", // nothing comes after it
		"a<template></ </template>no":    "a",   // the closing tag is a part of the comment
		"a<template></ x>no</template>b": "ab",
	})
}

func TestInsideTemplateAndSVGTheOwnRulesComeFirst(t *testing.T) {
	checkTexts(t, map[string]string{
		"a<template><!-- </template> -->no</template>b":               "ab",
		"a<template><script></template></script>no</template>b":       "ab",
		"a<template><style></template></style>no</template>b":         "ab",
		"a<template><noscript></template></noscript>no</template>b":   "ab",
		"a<template><title></template></title>no</template>b":         "ab",
		"a<svg><!-- </svg> -->no</svg>b":                              "ab",
		"a<svg><script></svg></script>no</svg>b":                      "ab",
		"a<svg><style></svg></style>no</svg>b":                        "ab",
		"a<svg><title></svg></title>no</svg>b":                        "ab",
		"a<svg><g x='</svg>'>no</svg>b":                               "ab",
		"a<svg><![CDATA[></svg>]]>no</svg>b":                          "ab",
		"a<svg><![CDATA[ no </svg>b":                                  "a",
		"a<template><!-- <template> --></template>b":                  "ab",
		"a<svg><title/>no</svg>b":                                     "ab", // it contains nothing there
		"a<svg><style/>no</svg>b":                                     "ab",
		"a<svg><script href='x'/>no</svg>b":                           "ab",
		"a<svg><title/></svg>b<title>no</title>c":                     "abc",
		"a<template><title/>no</template>no</title>no</template>b":    "ab", // outside svg the slash means nothing
		"a<template><svg><title/>no</template>no</title></template>b": "ab",
	})
}

func TestTagsInsideALineVanishAndOthersBecomeASpace(t *testing.T) {
	pages := map[string]string{
		"a<br>b": "a b", "a<p>b</p>c": "a b c", "a<unknown>b": "a b", "a<BR/>b": "a b", "a<img alt='x'>b": "a b",
		"a<!doctype html>b": "a b", "a<?xml version='1.0'?>b": "a b", "a<!>b": "a b", "a<? it's >b": "a b",
		"a<b-c>b": "a b", "a<code-block>b</code-block>c": "a b c", "a<s:x>b": "a b",
	}
	for name := range strings.FieldsSeq("a abbr b bdi bdo cite code data dfn em font i kbd mark q s samp small span strong sub sup time tt u var wbr") {
		pages["x<"+name+">y</"+name+">z"] = "xyz"
		pages["x<"+strings.ToUpper(name)+" class='c'>y</"+strings.ToUpper(name)+"\n>z"] = "xyz"
	}
	checkTexts(t, pages)
}

func TestWhereATagStartsAndEnds(t *testing.T) {
	checkTexts(t, map[string]string{
		"1 < 2":                "1 < 2",
		"a<1>b":                "a<1>b",
		"a<>b":                 "a<>b",
		"a< p>b":               "a< p>b",
		"a<":                   "a<",
		"a<é>b":                "a<é>b",
		"<<<<":                 "<<<<",
		"a > b":                "a > b",
		`a<b x="1>2">c`:        "ac",
		`a<b x='1>2'>c`:        "ac",
		`a<b x = "1>2">c`:      "ac",
		"a<b x=1>2</b>":        "a2",
		"a<b x=it's>c<b y='>d": "ac", // the second quote mark opens a value that never ends
		"a<b x=it's>c</b>d'>":  "acd'>",
		`a<b ">c</b>d">`:       `acd">`, // a mark that is not behind = opens nothing
		`a<b ="x>c</b>">`:      `ac">`,
		`a<b x=">c`:            "a",
		"a<b":                  "a",
		"a<b x":                "a",
		"a<p":                  "a",
		"a<!doctype":           "a",
		"a<b x=>c":             "ac",
		"a<b x= \n 'y>'\tz>c":  "ac",
		"a<b x='y'z='>'>c":     "ac",
		"a<b/x='>'>c":          "ac",
		"a<b x/='>'>c":         "a'>c", // behind the slash a new name starts with =
		"a<b x y = '>'>c":      "ac",
	})
}

func TestReferencesAreReadOnce(t *testing.T) {
	checkTexts(t, map[string]string{
		"&lt;value&gt;":                  "<value>",
		"&amp;lt;":                       "&lt;",
		"&amp;amp;amp;":                  "&amp;amp;",
		"can&#8217;t":                    "can't",
		"can&#x2019;t":                   "can't",
		"&ldquo;a&rdquo;&nbsp;b":         `"a" b`,
		"&lt;script&gt;a&lt;/script&gt;": "<script>a</script>",
		"&unknown; &#; &":                "&unknown; &#; &",
		"a&shy;b&#8203;c":                "abc",
		"a&#10;&#32;b":                   "a b",
		"<b title='&quot;'>a</b>":        "a",
		"<p>&copy; 2026</p>":             "© 2026",
	})
}

func TestThePlainForm(t *testing.T) {
	for text, want := range map[string]string{
		"\u2018a\u2019 \u201ab\u201b":            "'a' 'b'",
		"\u201ca\u201d \u201eb\u201f":            `"a" "b"`,
		"a\u200bb\u2060c\ufeffd\u00ade":          "abcde",
		"a \t\r\n\f\v b":                         "a b",
		"a\u00a0\u202f\u2003\u3000\u2028\u0085b": "a b",
		"a \u200b b":                             "a b", // what vanishes does not split a run of white space
		"\n a \u00a0":                            "a",
		"\u200b \ufeff":                          "",
		"Aa \u2013 \u2014 - _ \u2032 ` \u00ab é": "Aa \u2013 \u2014 - _ \u2032 ` \u00ab é",
		"": "",
	} {
		got := Plain(text)
		if got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
		if again := Plain(got); again != got {
			t.Errorf("%q changes a second time: %q", got, again)
		}
	}
}

func TestOnlyAWholeQuoteIsFound(t *testing.T) {
	for _, test := range []struct {
		text, quote string
		want        bool
	}{
		{"within 30 days.", "30 days", true},
		{"30 days", "30 days", true},
		{"within 130 days", "30 days", false},
		{"30 daystar", "30 days", false},
		{"30 days2", "30 days", false},
		{"restore-db-instance", "restore-db", false},
		{"restore-db_x", "restore-db", false},
		{"pre-restore-db", "restore-db", false},
		{"_restore-db", "restore-db", false},
		{"(restore-db)", "restore-db", true},
		{"é30 days", "30 days", false},
		{"30 days漢", "30 days", false},
		{"cafe\u0301", "cafe", false}, // the last letter is another one
		{"130 days, then 30 days", "30 days", true},
		{"130 days, then 230 days", "30 days", false},
		{"a-a-a a", "a", true},
		{"aab aab", "ab", false},
		{"éa éé", "é", false},
		{"éa é", "é", true},
		{"x<key> y", "<key>", true}, // it starts and ends with a sign
		{"x--key", "--key", true},
		{"x--keys", "--key", false},
		{"anything", "", false},
		{"", "", false},
		{"", "a", false},
		{"a b", "A b", false},
		{"it's \"so\"", "it\u2019s  \u201cso\u201d", true},
		{"a b", " \u200b ", false}, // nothing is left of the quote
	} {
		if got := Has(test.text, test.quote); got != test.want {
			t.Errorf("%q in %q: got %v", test.quote, test.text, got)
		}
	}
}

func TestTheExamplesOfTheSpecification(t *testing.T) {
	const sentence = "To enable the KMS key, use EnableKey."
	for _, test := range []struct {
		page, quote string
		want        bool
	}{
		{"<p>To enable the KMS key,\nuse <a href=\"x\"><code>EnableKey</code></a>.</p>", sentence, true},
		{"to enable the KMS key, use EnableKey.", sentence, false},
		{"To enable the KMS key, call EnableKey.", sentence, false},
		{"<!-- " + sentence + " -->", sentence, false},
		{"<script>" + sentence + "</script>", sentence, false},
		{"enable-key --key-id &lt;value&gt;", "enable-key --key-id <value>", true},
		{"you can&#8217;t retrieve", "you can't retrieve", true},
		{"within 130 days", "30 days", false},
		{"restore-db-instance", "restore-db", false},
		{"1<!-- > -->30 days", "30 days", false},
		{"<svg/>" + sentence, sentence, true},
		{"<template>a<template>b</template>" + sentence + "</template>", sentence, false},
	} {
		if got := Has(Read([]byte(test.page)), test.quote); got != test.want {
			t.Errorf("%q: got %v", test.page, got)
		}
	}
}
