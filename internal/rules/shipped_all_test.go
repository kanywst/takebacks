package rules

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// These tests hold for every rule that ships. Each has something made up that it
// has to refuse.

// readers are the commands that a check or a note may show: how one starts, and
// what may follow, "" for nothing. Names and values that are filled in are left out.
var readers = []struct {
	start     string
	mayFollow []string
}{
	{"git reflog", []string{""}},
	{"git status --short --untracked-files=all --ignore-submodules=none", []string{""}},
	{"git show --no-patch", []string{""}},
	{"git ls-remote", []string{""}},
	{"git fsck --unreachable", []string{""}},
	{"git config --get", []string{"gc.reflogExpireUnreachable", "gc.reflogExpire", "gc.pruneExpire"}},
	{"gh repo view", []string{"--json isFork", "--json forkCount"}},
	{"kubectl get pv", []string{""}},
	{"helm history", []string{""}},
	{"terraform state pull", []string{""}},
	{"aws s3api get-bucket-versioning --bucket", []string{""}},
	{"aws s3api list-object-versions --bucket", []string{"--prefix"}},
	{"aws s3api get-bucket-lifecycle-configuration --bucket", []string{""}},
	{"aws kms describe-key --key-id", []string{""}},
	{"aws secretsmanager describe-secret --secret-id", []string{""}},
	{"aws dynamodb describe-continuous-backups --table-name", []string{""}},
	{"aws dynamodb list-backups --backup-type SYSTEM", []string{""}},
	{"aws rds describe-db-instances --db-instance-identifier", []string{""}},
	{"aws rds describe-db-instance-automated-backups", []string{""}},
	{"aws rds describe-db-snapshots", []string{"--db-snapshot-identifier", "--snapshot-type manual", "--snapshot-type awsbackup"}},
	{"aws ec2 list-volumes-in-recycle-bin", []string{"", "--volume-ids"}},
	{"aws ec2 list-snapshots-in-recycle-bin", []string{""}},
	{"aws ec2 list-images-in-recycle-bin", []string{""}},
	{"aws rbin list-rules --resource-type", []string{"EBS_VOLUME", "EBS_SNAPSHOT", "EC2_IMAGE"}},
	{"aws rbin get-rule --identifier", []string{""}},
	{"aws organizations describe-account --account-id", []string{""}},
	{"gcloud projects describe", []string{""}},
	{"gcloud iam service-accounts describe", []string{""}},
	{"gcloud storage buckets describe", []string{"gs://<bucket>"}},
	{"gcloud storage ls", []string{"--soft-deleted --exhaustive --full", "--all-versions"}},
	{"gcloud kms keys describe", []string{""}},
	{"gcloud kms keys versions describe", []string{"--key"}},
	{"gcloud sql instances describe", []string{""}},
	{"gcloud sql backups list", []string{""}},
	{"bq show --format=prettyjson", []string{""}},
	{"az keyvault show --name", []string{""}},
	{"az keyvault show-deleted --name", []string{""}},
	{"az keyvault secret show-deleted --vault-name", []string{"--name"}},
	// It can send anything anywhere, so only this one call is allowed.
	{"az rest --method get --url", []string{"https://graph.microsoft.com/v1.0/directory/deletedItems/microsoft.graph.application"}},
}

func onlyReads(command string) bool {
	words := slices.DeleteFunc(strings.Fields(command), func(word string) bool {
		return strings.HasPrefix(word, "<") && strings.HasSuffix(word, ">")
	})
	command = strings.Join(words, " ")
	for _, reader := range readers {
		rest, fits := strings.CutPrefix(command+" ", reader.start+" ")
		if fits && slices.Contains(reader.mayFollow, strings.TrimSpace(rest)) {
			return true
		}
	}
	return false
}

func TestCommandsOfChecksAndNotesOnlyRead(t *testing.T) {
	for _, rule := range Shipped().All() {
		for _, outcome := range rule.Outcomes {
			var shown []*CommandTemplate
			for _, check := range outcome.Checks {
				shown = append(shown, check.Command)
			}
			for _, note := range outcome.Notes {
				shown = append(shown, note.Command)
			}
			for _, step := range outcome.UndoSteps {
				if step.Command != nil && step.Command.IsReadOnly == Yes {
					shown = append(shown, step.Command)
				}
			}
			for _, command := range shown {
				if command != nil && !onlyReads(command.Text) {
					t.Errorf("%s: %q is not in the list of commands that only read", rule.CommandName, command.Text)
				}
			}
		}
	}
	for command, want := range map[string]bool{
		"git reflog": true, "git show --no-patch <last-commit>": true, "gh repo view <repository> --json isFork": true,
		"git ls-remote <remote>": true, "git ls-remote <remote> --upload-pack": false, "git push <remote>": false, "git push": false,
		"git reflog expire": false, "git reflog delete": false, "git reflogs": false, "git stash": false,
		"git fsck --unreachable --lost-found": false, "git show --no-patch --output": false,
		"git config --get": false, "git config --get core.editor": false, "git config gc.pruneExpire": false,
		"helm history <release>": true, "helm rollback <release> <revision>": false,
		"terraform state pull": true, "terraform state push -force <backup-file>": false, "kubectl get pv -w": false,
		"gh repo view <repository>": false, "gh repo view --web": false, "gh repo delete <repository>": false,
		"aws s3api delete-object --bucket <bucket>": false, "aws s3api list-object-versions --bucket <bucket>": false,
		"aws rds describe-db-snapshots --db-snapshot-identifier <snapshot>": true, "aws secretsmanager get-secret-value --secret-id <secret>": false,
		"aws rds delete-db-instance-automated-backup --dbi-resource-id <resource-id>": false, "aws rds describe-db-snapshots": false,
		"aws rbin get-rule --identifier <rule-id>": true, "aws rbin delete-rule --identifier <rule-id>": false, "aws rbin list-rules --resource-type": false,
		"aws ec2 restore-volume-from-recycle-bin --volume-id <volume-id>": false,
		"az keyvault show-deleted --name <vault>":                         true, "az keyvault purge --name <vault>": false, "az keyvault recover --name <vault>": false,
		"az keyvault secret show --vault-name <vault> --name <secret>": false, "gcloud projects delete <project>": false,
		"gcloud storage buckets describe gs://<bucket>": true, "gcloud storage buckets delete gs://<bucket>": false, "gcloud storage buckets describe": false,
		"gcloud storage ls --soft-deleted --exhaustive --full <object>": true, "gcloud storage cp <object> <object>": false, "gcloud storage restore <object>": false,
		"gcloud kms keys versions describe <version> --key <key>": true, "gcloud kms keys versions destroy <version> --key <key>": false,
		"gcloud sql backups list": true, "gcloud sql backups delete <backup-name>": false, "gcloud sql backups list --filter": false,
		"bq show --format=prettyjson <table>": true, "bq show <table>": false, "bq rm <table>": false, "bq cp --no_clobber <table> <new-table>": false,
		"az rest --method get --url https://graph.microsoft.com/v1.0/directory/deletedItems/microsoft.graph.application":        true,
		"az rest --method delete --url https://graph.microsoft.com/v1.0/directory/deletedItems/microsoft.graph.application":     false,
		"az rest --method get --url https://graph.microsoft.com/v1.0/directory/deletedItems":                                    false,
		"az rest --method get --url https://example.com/v1.0/directory/deletedItems/microsoft.graph.application":                false,
		"az rest --url https://graph.microsoft.com/v1.0/directory/deletedItems/microsoft.graph.application":                     false,
		"az rest --method get --url https://graph.microsoft.com/v1.0/directory/deletedItems/microsoft.graph.application --body": false,
	} {
		if onlyReads(command) != want {
			t.Errorf("%s: got %v", command, !want)
		}
	}
}

// followers has the words that come right after each tool in the names of the
// commands and in the commands that are shown.
func (c Catalogue) followers() map[string][]string {
	next := map[string][]string{}
	add := func(command string) {
		if words := strings.Fields(command); len(words) > 1 && !strings.HasPrefix(words[1], "<") {
			next[words[0]] = append(next[words[0]], words[1])
		}
	}
	for _, rule := range c.rules {
		add(rule.CommandName)
		for _, outcome := range rule.Outcomes {
			for _, step := range outcome.UndoSteps {
				if step.Command != nil {
					add(step.Command.Text)
				}
			}
			for _, check := range outcome.Checks {
				if check.Command != nil {
					add(check.Command.Text)
				}
			}
			for _, note := range outcome.Notes {
				if note.Command != nil {
					add(note.Command.Text)
				}
			}
		}
	}
	return next
}

// texts are all words of a rule that a person reads, without the quotes.
func (r Rule) texts() []string {
	texts := []string{r.Things.Kind}
	for _, outcome := range r.Outcomes {
		for _, claim := range outcome.Claims {
			texts = append(texts, claim.Wording, claim.WordingForSeveral, claim.WordingWithoutName, claim.SourceHeading)
		}
		for _, step := range outcome.UndoSteps {
			texts = append(texts, step.Sentence, step.SourceHeading)
		}
		for _, check := range outcome.Checks {
			texts = append(texts, check.Text)
		}
		for _, note := range outcome.Notes {
			texts = append(texts, note.Text)
		}
	}
	return texts
}

// linesToType gives each text that has a tool with one of its subcommands. Such a
// line would miss the place, and it has no quote.
func (c Catalogue) linesToType() []string {
	var found []string
	next := c.followers()
	for _, rule := range c.rules {
		for _, text := range rule.texts() {
			words := strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune(" \"'`,.:;()", r) })
			for i := 1; i < len(words); i++ {
				if slices.Contains(next[words[i-1]], words[i]) {
					found = append(found, rule.CommandName+": "+text)
				}
			}
		}
	}
	return found
}

func TestNoTextHasALineToType(t *testing.T) {
	for _, line := range Shipped().linesToType() {
		t.Error(line)
	}
	for text, want := range map[string]int{
		`first, use "gh repo" to look at it`: 1, "or run gh: repo is next": 1, "gh keeps the repo": 0, "the repo of gh": 0,
	} {
		wrong := ghRepoArchive()
		wrong.Outcomes = slices.Clone(wrong.Outcomes)
		wrong.Outcomes[0].Notes = []Note{{Text: text, ShownWhen: NoteAlways}}
		if got := New(wrong).linesToType(); len(got) != want {
			t.Errorf("%q: got %q", text, got)
		}
	}
}

// missingIn names each quote that does not stand with its page between the same
// two headings. Line breaks and spaces do not count.
func missingIn(document string, quotes []QuoteUse) []string {
	oneLine := func(text string) string { return strings.Join(strings.Fields(text), " ") }
	sections := regexp.MustCompile(`(?m)^#+ `).Split(document, -1)
	for i := range sections {
		sections[i] = oneLine(sections[i])
	}
	var missing []string
	for _, use := range quotes {
		if !slices.ContainsFunc(sections, func(section string) bool {
			return strings.Contains(section, "<"+use.Page+">") && strings.Contains(section, oneLine(use.Quote))
		}) {
			missing = append(missing, use.CommandName+": "+use.Quote+" on "+use.Page)
		}
	}
	return missing
}

func TestTheCollectionHasEveryQuote(t *testing.T) {
	document, err := os.ReadFile("../../docs/sources.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, quote := range missingIn(string(document), Shipped().Quotes()) {
		t.Error(quote)
	}
	quote := []QuoteUse{{Evidence: Evidence{Quote: "It comes back.", Page: "https://example.com/a"}}}
	for text, want := range map[string]int{
		"### demo\n\n<https://example.com/a>\n\n> It comes\n  back.\n": 0,
		"### demo\n\n<https://example.com/a>\n\n> It is back.\n":       1,
		"### demo\n\n<https://example.com/b>\n\n> It comes back.\n":    1,
		"<https://example.com/a>\n\n### demo\n\n> It comes back.\n":    1,
	} {
		if got := missingIn(text, quote); len(got) != want {
			t.Errorf("%q: got %q", text, got)
		}
	}
}

// triedWith has the rules whose undo was run for real, and the program.
var triedWith = map[string]string{"git reset": "git", "git branch": "git", "git push": "git", "terraform state rm": "terraform"}

func (c Catalogue) triedWithoutTrace() []string {
	var wrong []string
	for _, rule := range c.rules {
		for _, outcome := range rule.Outcomes {
			program, version, _ := strings.Cut(outcome.Tried.With, " ")
			isKnown := program != "" && triedWith[rule.CommandName] == program && regexp.MustCompile(`^\d+(\.\d+)+$`).MatchString(version)
			if outcome.Tried.State == TriedYes && !isKnown {
				wrong = append(wrong, rule.CommandName+": "+outcome.CaseName)
			}
		}
	}
	return wrong
}

func TestWhatWasTriedCanBeTraced(t *testing.T) {
	for _, outcome := range Shipped().triedWithoutTrace() {
		t.Errorf("%s: nobody noted this trial", outcome)
	}
	tried := func(name, with string) Catalogue {
		return New(Rule{CommandName: name, Outcomes: []Outcome{{Tried: Tried{State: TriedYes, With: with, On: Date{2026, time.December, 28}}}}})
	}
	for _, wrong := range []Catalogue{
		tried("gh repo archive", "gh 2.1.0"), tried("git reset", "terraform 1.2.3"), tried("git reset", "git"), tried("git reset", ""),
	} {
		if len(wrong.triedWithoutTrace()) != 1 {
			t.Errorf("%+v has to be refused", wrong.rules[0].Outcomes[0].Tried)
		}
	}
	if got := tried("git reset", "git 2.98.0").triedWithoutTrace(); len(got) > 0 {
		t.Errorf("got %q", got)
	}
}
