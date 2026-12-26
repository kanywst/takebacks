package plain

import "testing"

func TestPlainNamesAreKeptAsTheyAre(t *testing.T) {
	for _, text := range []string{
		"a", "Z9", "octo/demo", "my-bucket", "report.csv", "a_b", "git@example.com:x",
		"arn:aws:kms:eu-west-1:111122223333:key/1234", "https://sqs.example/orders", ".", "/", "a-",
	} {
		name, ok := New(text)
		if !ok {
			t.Errorf("%q was refused", text)
		}
		if name.String() != text {
			t.Errorf("got %q, want %q", name, text)
		}
	}
}

func TestEverythingElseIsRefused(t *testing.T) {
	for _, text := range []string{
		"", "-a", "--force", "-", "a b", "a;b", "a$b", "$(a)", "`a`", "a'b", `a"b`, "a\nb", "a\tb", "a\\b", "a|b",
		"a&b", "a<b", "a>b", "a*", "a?", "[a]", "{a}", "~a", "a%b", "a+b", "a,b", "a=b", "a#b", "a!b", "(a)", "a^b",
		"é", "а", "a\x00", "a\xff", "a\u202eb",
	} {
		if name, ok := New(text); ok || name != (Name{}) {
			t.Errorf("%q was accepted as %q", text, name)
		}
	}
}
