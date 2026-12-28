package engine

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/kanywst/takebacks/internal/demo"
	"github.com/kanywst/takebacks/internal/rules"
)

// paster is a shell that can do no harm. It finds only stand-ins that print
// their arguments, and it works in an empty folder.
type paster struct {
	tools, folder string
}

// standIns are all tools that the rules have.
var standIns = []string{"aws", "gh", "docker", "git", "npm", "rm", "kubectl", "helm", "terraform", "gcloud", "bq", "az", "railway", "demo", "erase"}

func newPaster(t *testing.T) paster {
	t.Helper()
	p := paster{tools: t.TempDir(), folder: t.TempDir()}
	const standIn = "#!/bin/sh\nprintf '%s\\0' \"${0##*/}\" \"$@\"\n"
	for _, tool := range standIns {
		if err := os.WriteFile(filepath.Join(p.tools, tool), []byte(standIn), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

// paste gives the words that arrived at the stand-in, or none when the shell did
// not start it. Nothing may appear in the folder.
func (p paster) paste(t *testing.T, command string) []string {
	t.Helper()
	shell := exec.Command("/bin/sh", "-c", command)
	shell.Dir, shell.Env = p.folder, []string{"PATH=" + p.tools}
	output, err := shell.Output()
	if files, readErr := os.ReadDir(p.folder); readErr != nil || len(files) > 0 {
		t.Fatalf("%q left something behind: %v %v", command, files, readErr)
	}
	if err != nil {
		if len(output) > 0 {
			t.Errorf("%q failed after it had started a tool: %q", command, output)
		}
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(output), "\x00"), "\x00")
}

func commandsOf(result ThingResult) []string {
	var all []string
	for _, shown := range slices.Concat(result.Checks, result.UndoSteps, result.Notes) {
		if shown.Command != "" {
			all = append(all, shown.Command)
		}
	}
	return all
}

const placeOptions = " --region eu-west-1 --profile prod"

func TestCommandsArriveAsTheyAreMeant(t *testing.T) {
	const (
		arn     = "arn:aws:kms:eu-west-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab"
		longKey = "backups/2026/december/a-long-name-that-goes-on-and-on-and-on/customers_and_orders.2026-12-26.csv.gz"
	)
	p := newPaster(t)
	for _, test := range []struct {
		command string
		want    []string
	}{
		{"gh repo archive octo/demo", []string{"gh repo unarchive octo/demo"}},
		{"gh repo archive", []string{"gh repo unarchive"}},
		{
			"aws kms schedule-key-deletion --profile prod --key-id " + arn + " --region=eu-west-1",
			[]string{
				"aws kms cancel-key-deletion --key-id " + arn + " --profile prod --region eu-west-1",
				"aws kms enable-key --key-id " + arn + " --profile prod --region eu-west-1",
				"aws kms describe-key --key-id " + arn + " --profile prod --region eu-west-1",
			},
		},
		{
			"aws s3 rm s3://my-bucket/" + longKey + placeOptions,
			[]string{
				"aws s3api get-bucket-versioning --bucket my-bucket" + placeOptions,
				"aws s3api list-object-versions --bucket my-bucket --prefix " + longKey + placeOptions,
				"aws s3api delete-object --bucket my-bucket --key " + longKey + " --version-id <delete-marker-version>" + placeOptions,
				"aws s3api get-bucket-lifecycle-configuration --bucket my-bucket" + placeOptions,
			},
		},
		{
			"aws secretsmanager delete-secret --secret-id prod/db" + placeOptions,
			[]string{
				"aws secretsmanager restore-secret --secret-id prod/db" + placeOptions,
				"aws secretsmanager describe-secret --secret-id prod/db" + placeOptions,
			},
		},
		{
			"aws dynamodb delete-table --table-name my_orders.1",
			[]string{
				"aws dynamodb describe-continuous-backups --table-name my_orders.1", "aws dynamodb list-backups --backup-type SYSTEM",
				"aws dynamodb restore-table-from-backup --target-table-name my_orders.1 --backup-arn <backup-arn>",
			},
		},
		{
			"aws rds delete-db-instance --db-instance-identifier my-orders --final-db-snapshot-identifier=my-last" + placeOptions,
			[]string{
				"aws rds restore-db-instance-from-db-snapshot --db-instance-identifier my-orders --db-snapshot-identifier my-last" + placeOptions,
				"aws rds describe-db-snapshots --db-snapshot-identifier my-last" + placeOptions,
			},
		},
		{
			"aws rds delete-db-instance --db-instance-identifier my-orders --skip-final-snapshot --no-delete-automated-backups",
			[]string{
				"aws rds describe-db-instances --db-instance-identifier my-orders", "aws rds describe-db-instance-automated-backups",
				"aws rds restore-db-instance-to-point-in-time --source-dbi-resource-id <resource-id> --target-db-instance-identifier my-orders --use-latest-restorable-time",
				"aws rds describe-db-instance-automated-backups",
			},
		},
		{
			"aws ec2 delete-volume --volume-id vol-0123" + placeOptions,
			[]string{
				"aws rbin list-rules --resource-type EBS_VOLUME" + placeOptions, "aws ec2 list-volumes-in-recycle-bin --volume-ids vol-0123" + placeOptions,
				"aws ec2 restore-volume-from-recycle-bin --volume-id vol-0123" + placeOptions,
				"aws rbin get-rule --identifier <rule-id>" + placeOptions, "aws ec2 list-volumes-in-recycle-bin --volume-ids vol-0123" + placeOptions,
			},
		},
		{
			"aws ec2 delete-snapshot --snapshot-id=snap-0123",
			[]string{
				"aws rbin list-rules --resource-type EBS_SNAPSHOT", "aws ec2 list-snapshots-in-recycle-bin",
				"aws ec2 restore-snapshot-from-recycle-bin --snapshot-id snap-0123",
				"aws rbin get-rule --identifier <rule-id>", "aws ec2 list-snapshots-in-recycle-bin",
			},
		},
		{
			"aws ec2 deregister-image --image-id ami-0123 --delete-associated-snapshots",
			[]string{
				"aws rbin list-rules --resource-type EC2_IMAGE", "aws rbin list-rules --resource-type EBS_SNAPSHOT",
				"aws ec2 list-images-in-recycle-bin", "aws ec2 list-snapshots-in-recycle-bin",
				"aws ec2 restore-snapshot-from-recycle-bin --snapshot-id <snapshot-id>", "aws ec2 restore-image-from-recycle-bin --image-id ami-0123",
				"aws rbin get-rule --identifier <rule-id>", "aws ec2 list-images-in-recycle-bin",
			},
		},
		{"aws organizations close-account --account-id 123456789012", []string{"aws organizations describe-account --account-id 123456789012"}},
		{
			"git -C ../site reset --hard HEAD~3",
			[]string{
				"git -C ../site status --short --untracked-files=all --ignore-submodules=none",
				"git -C ../site reflog", "git -C ../site branch rescue <commit-from-the-reflog>",
				"git -C ../site config --get gc.reflogExpireUnreachable", "git -C ../site config --get gc.reflogExpire",
			},
		},
		{
			"git branch -D fix/a-b_c.1",
			[]string{
				"git show --no-patch <last-commit>", "git branch fix/a-b_c.1 <last-commit>", "git reflog", "git config --get gc.pruneExpire",
			},
		},
		{
			"git -C ../site push --force https://example.com/octo/demo.git fix/a",
			[]string{
				"git -C ../site ls-remote https://example.com/octo/demo.git", "git -C ../site show --no-patch <old-commit>",
				"git -C ../site push https://example.com/octo/demo.git <old-commit>:refs/heads/rescue",
			},
		},
		{"git -C ../site stash drop", []string{"git -C ../site fsck --unreachable"}},
		{"gh repo delete octo/demo", []string{"gh repo view octo/demo --json isFork", "gh repo view octo/demo --json forkCount"}},
		{
			"kubectl -n prod delete pvc data-web-0 --context east",
			[]string{"kubectl get pv --namespace prod --context east", "kubectl get pv --namespace prod --context east"},
		},
		{
			"helm uninstall my-web.1 --keep-history -n prod",
			[]string{"helm rollback my-web.1 <revision> --namespace prod", "helm history my-web.1 --namespace prod"},
		},
		{"terraform state rm module.a", []string{"terraform state pull", "terraform state push -force <backup-file>", "terraform state pull"}},
		{
			"gcloud projects delete my-project --account ci@example.com --configuration=work",
			[]string{
				"gcloud projects undelete my-project --account ci@example.com --configuration work",
				"gcloud projects describe my-project --account ci@example.com --configuration work",
			},
		},
		{
			"gcloud iam service-accounts delete ci@my-project.iam.gserviceaccount.com --project main",
			[]string{
				"gcloud iam service-accounts undelete <unique-id> --project main",
				"gcloud iam service-accounts describe ci@my-project.iam.gserviceaccount.com --project main",
				"gcloud iam service-accounts describe ci@my-project.iam.gserviceaccount.com --project main",
			},
		},
		{
			"gcloud storage rm gs://my-photos/" + longKey,
			[]string{
				"gcloud storage buckets describe gs://my-photos", "gcloud storage ls --soft-deleted --exhaustive --full gs://my-photos/" + longKey,
				"gcloud storage restore gs://my-photos/" + longKey,
				"gcloud storage buckets describe gs://my-photos", "gcloud storage ls --all-versions gs://my-photos/" + longKey,
			},
		},
		{
			"gcloud kms keys versions destroy 2 --location=global --key web --keyring prod",
			[]string{
				"gcloud kms keys describe web --location global --keyring prod", "gcloud kms keys versions describe 2 --key web --location global --keyring prod",
				"gcloud kms keys versions restore 2 --key web --location global --keyring prod",
				"gcloud kms keys versions enable 2 --key web --location global --keyring prod",
				"gcloud kms keys versions describe 2 --key web --location global --keyring prod",
			},
		},
		{
			"gcloud sql instances delete my-orders --enable-final-backup",
			[]string{
				"gcloud sql backups list", "gcloud sql backups restore <backup-name> --restore-instance <new-instance>",
				"gcloud sql instances describe my-orders", "gcloud sql backups list", "gcloud sql backups list",
			},
		},
		{
			"bq --location=EU rm -f -t my-project:shop.orders",
			[]string{
				"bq --location EU show --format=prettyjson my-project:shop.orders",
				"bq --location EU cp --no_clobber my-project:shop.orders@<time-before> <new-table>",
			},
		},
		{
			"bq rm -r shop",
			slices.Repeat([]string{"bq show --format=prettyjson shop"}, 4),
		},
		{
			"az keyvault delete -n my-vault -g web --subscription main",
			[]string{
				"az keyvault show --name my-vault --subscription main", "az keyvault show-deleted --name my-vault --subscription main",
				"az keyvault recover --name my-vault --subscription main", "az keyvault show-deleted --name my-vault --subscription main",
			},
		},
		{
			"az keyvault secret delete -n my-db --vault-name=my-vault",
			[]string{
				"az keyvault show --name my-vault", "az keyvault secret show-deleted --vault-name my-vault --name my-db",
				"az keyvault secret recover --vault-name my-vault --name my-db", "az keyvault secret show-deleted --vault-name my-vault --name my-db",
			},
		},
		{
			"az ad app delete --id my-app",
			[]string{"az rest --method get --url https://graph.microsoft.com/v1.0/directory/deletedItems/microsoft.graph.application"},
		},
		{"railway volume delete --volume my-data --project my-shop -e production", nil},
	} {
		commands := commandsOf(onlyResult(t, askShipped(test.command, nil)))
		if !slices.Equal(commands, test.want) {
			t.Errorf("%s: got\n%s", test.command, strings.Join(commands, "\n"))
		}
		for _, command := range commands {
			filled := regexp.MustCompile("<[a-z-]+>").ReplaceAllString(command, "PLACEHOLDER")
			if got := p.paste(t, filled); !slices.Equal(got, strings.Fields(filled)) {
				t.Errorf("%q arrived as %q", filled, got)
			}
		}
	}
}

func TestAPlaceholderLeftInStartsNothing(t *testing.T) {
	p := newPaster(t)
	for _, command := range []string{s3Object, s3Object + placeOptions} {
		found := false
		for _, shown := range onlyResult(t, askShipped(command, nil)).UndoSteps {
			if strings.Contains(shown.Command, "<delete-marker-version>") {
				found = true
				if got := p.paste(t, shown.Command); got != nil {
					t.Errorf("%q started a tool with %q", shown.Command, got)
				}
			}
		}
		if !found {
			t.Errorf("%s: no placeholder in the undo steps", command)
		}
	}
}

// placeholderCalls have placeholders in the middle, at the end and side by side.
// The names that can be copied start with INPUT.
var placeholderCalls = []string{
	`gh repo archive "$REPO"`,
	kms + `--key-id "$KEY"`,
	kms + `--key-id "$KEY" --region INPUT-region`,
	kms + `--key-id INPUT-key --region "$R" --profile INPUT-profile`,
	`aws s3 rm "s3://$B/a"`,
	"aws s3 rm 's3://x;reboot/INPUT-key' --region INPUT-region",
	`aws s3 rm "s3://INPUT-bucket/$KEY"`,
	`aws --profile "$P" s3 rm s3://INPUT-bucket/INPUT-key`,
	`aws secretsmanager delete-secret --secret-id "$S" --region INPUT-region`,
	`aws dynamodb delete-table --table-name "$T"`,
	`aws rds delete-db-instance --db-instance-identifier "$DB" --final-db-snapshot-identifier INPUT-snapshot`,
	`aws rds delete-db-instance --db-instance-identifier INPUT-db --final-db-snapshot-identifier "$S" --profile "$P"`,
	`aws rds delete-db-instance --db-instance-identifier INPUT-db --skip-final-snapshot --no-delete-automated-backups`,
	`aws ec2 terminate-instances --instance-ids INPUT-id --region "$R"`,
	`aws ec2 delete-volume --volume-id "$ID" --region INPUT-region`,
	`aws ec2 delete-snapshot --snapshot-id INPUT-id --profile "$P"`,
	`aws ec2 deregister-image --image-id INPUT-id --delete-associated-snapshots --region INPUT-region`,
	`aws organizations close-account --account-id "$ID" --profile INPUT-profile`,
	`gh repo delete "$REPO"`,
	`git -C "$DIR" reset --hard INPUT-commit`,
	"git -C INPUT-folder reset --hard",
	`git branch -D "INPUT-$NAME"`,
	`git -C "$DIR" branch -D INPUT-branch 'INPUT;b'`,
	`git push --force "https://host/$R" INPUT-branch`,
	`git -C "$DIR" push --force-with-lease INPUT-remote "INPUT-$B"`,
	"git push -f",
	`git -C "$DIR" stash drop INPUT-entry`,
	`git -C "$DIR" stash clear`,
	`kubectl delete pvc INPUT-claim --context "$C" --cluster INPUT-cluster`,
	`kubectl -n "$N" delete persistentvolumeclaim INPUT-claim --as=INPUT-user`,
	`kubectl delete persistentvolumeclaims INPUT-claim --kubeconfig "$K"`,
	`helm uninstall "INPUT-$R" INPUT-release --keep-history --kube-context "$C" --namespace INPUT-namespace`,
	`gcloud projects delete "$P" --account INPUT-account --configuration "$C" --project INPUT-project`,
	`gcloud iam service-accounts delete "$A" --project INPUT-project`,
	`gcloud storage rm "gs://$B/INPUT-object" --project INPUT-project`,
	`gcloud storage rm "gs://INPUT-bucket/$NAME" gs://INPUT-bucket/INPUT-object --account "$A"`,
	`gcloud kms keys versions destroy INPUT-version --key "$K" --keyring INPUT-ring --location INPUT-location`,
	`gcloud kms keys versions destroy "$V" --key INPUT-key --keyring "$R" --location INPUT-location`,
	`gcloud sql instances delete "INPUT-$DB" --enable-final-backup --project INPUT-project`,
	`gcloud sql instances delete INPUT-instance --account "$A"`,
	`bq --project_id INPUT-project rm -t "INPUT.$T"`,
	`bq --location "$L" --project_id INPUT-project rm -t INPUT-table`,
	`bq --project_id INPUT-project rm -r "INPUT_$D"`,
	`az keyvault delete --name "$V" --subscription INPUT-subscription`,
	`az keyvault secret delete --vault-name "$V" --name INPUT-secret --subscription INPUT-subscription`,
	`az keyvault secret delete --vault-name INPUT-vault --name "$S"`,
	`demo -C "$DIR" delete week/INPUT-name --place INPUT-place`,
	`demo drop "INPUT-$N"`,
	`demo clear "INPUT-$S" INPUT-name --place INPUT-place`,
	`demo -C "$DIR" clear INPUT-shelf "INPUT-$N"`,
	"demo clear https://INPUT:s3cret@host/r.git",
	"demo delete 'a;b/INPUT-name' --site INPUT-site",
	"demo delete 'INPUT-kind/c;d' --site INPUT-site",
}

// commandsWithPlaceholders gives what is shown for the calls above.
func commandsWithPlaceholders(t *testing.T) []string {
	t.Helper()
	var all []string
	for _, call := range placeholderCalls {
		ask := askShipped
		if strings.HasPrefix(call, "demo") {
			ask = askSecond
		}
		if strings.Contains(call, "--site") {
			ask = askDemo
		}
		found := slices.DeleteFunc(commandsOf(onlyResult(t, ask(call, nil))), func(c string) bool { return !strings.Contains(c, "<") })
		if len(found) == 0 {
			t.Errorf("%s: no command with a placeholder", call)
		}
		all = append(all, found...)
	}
	return all
}

func TestACommandWithPlaceholdersForNamesStartsNothing(t *testing.T) {
	p := newPaster(t)
	for _, command := range commandsWithPlaceholders(t) {
		if got := p.paste(t, command); got != nil {
			t.Errorf("%q started a tool with %q", command, got)
		}
	}
}

// In a folder with a file that is called like the placeholder, a shell does run
// the command. Even then, it must not write to a file that the input names.
func TestAFileCalledLikeThePlaceholder(t *testing.T) {
	p := newPaster(t)
	started := false
	for _, command := range commandsWithPlaceholders(t) {
		folder := t.TempDir()
		for rest := command; ; {
			_, after, found := strings.Cut(rest, "<")
			if !found {
				break
			}
			var name string
			name, rest, _ = strings.Cut(after, ">")
			if err := os.WriteFile(filepath.Join(folder, name), []byte("untouched"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		shell := exec.Command("/bin/sh", "-c", command)
		shell.Dir, shell.Env = folder, []string{"PATH=" + p.tools}
		if err := shell.Run(); err == nil {
			started = true
		}
		files, err := os.ReadDir(folder)
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			if strings.Contains(file.Name(), "INPUT") {
				t.Errorf("%q wrote to %q", command, file.Name())
			}
		}
	}
	if !started {
		t.Error("no command ran at all, so this shows nothing")
	}
}

var anyPlaceholder = regexp.MustCompile("<[a-z-]+>")

// Each place more makes twice as many mixes. The commands of these tools have up
// to that many places that they are only built, and pasted in the other tests.
const mostPlacesToPaste = 9

var toolsWithMorePlaces = []string{"kubectl", "helm"}

// TestEveryTemplateWithEveryMixOfNames fills all templates with names of which
// some are plain and some are not, and pastes the commands into a real shell.
func TestEveryTemplateWithEveryMixOfNames(t *testing.T) {
	catalogues := slices.Concat(rules.Shipped().All(), demo.First().All(), demo.Second().All())
	filled := 0
	p, pasted := newPaster(t), map[string]bool{}
	for _, rule := range catalogues {
		var placeOptions []rules.Option
		for _, option := range rule.Options {
			if option.SelectsPlace == rules.Yes && option.CarriedOver == rules.Yes {
				placeOptions = append(placeOptions, option)
			}
		}
		for _, template := range allTemplates(rule) {
			count := len(template.Placeholders) + len(placeOptions)
			if count > mostPlacesToPaste && !slices.Contains(toolsWithMorePlaces, rule.VendorTool) {
				t.Errorf("%s: %d places are too many to paste every mix", template.Text, count)
			}
			for mix := range 1 << count {
				name := func(i int) string {
					if mix&(1<<i) != 0 {
						return plainInput
					}
					return "INPUT;hostile"
				}
				m := matched{rule: rule, values: map[string]text{}}
				var x thing
				var byPerson []string // the places that a person has filled in
				for i, place := range template.Placeholders {
					switch place.FilledFrom {
					case rules.ThingPart:
						x.parts = append(x.parts, namePart{name: place.Source, text: name(i), isWhole: true})
					case rules.FirstWord:
						m.firstWord = &text{typed: name(i)}
					case rules.Person:
						if name(i) == plainInput {
							byPerson = append(byPerson, place.Name, plainInput)
						}
					default:
						m.values[place.Source] = text{typed: name(i)}
					}
				}
				for i, option := range placeOptions {
					m.places = append(m.places, place{option: option, value: text{typed: name(len(template.Placeholders) + i)}})
				}
				command := m.command(template, x)
				filled++
				if strings.Contains(command, ";") {
					t.Errorf("%s: got %q", template.Text, command)
				}
				for _, after := range strings.Split(command, ">")[1:] {
					if word, _, _ := strings.Cut(strings.TrimPrefix(after, " "), " "); strings.Contains(word, "INPUT") {
						t.Errorf("%s: a name follows a placeholder in %q", template.Text, command)
					}
				}
				if count > mostPlacesToPaste {
					continue
				}
				command = strings.NewReplacer(byPerson...).Replace(command)
				var want []string
				if isFull := mix == 1<<count-1; isFull {
					// A name after a place for a person is left to the person too.
					if len(byPerson) == 0 && strings.Contains(command, "<") {
						t.Errorf("%s: a place is not filled in %q", template.Text, command)
					}
					command = anyPlaceholder.ReplaceAllString(command, plainInput)
					want = wordsOf(template.Text, placeOptions)
				}
				if pasted[command] {
					continue
				}
				pasted[command] = true
				if got := p.paste(t, command); !slices.Equal(got, want) {
					t.Errorf("%q arrived as %q, want %q", command, got, want)
				}
			}
		}
	}
	if filled < 50 {
		t.Errorf("only %d commands were filled", filled)
	}
	if len(pasted) < 500 {
		t.Errorf("only %d commands were pasted", len(pasted))
	}
}

const plainInput = "INPUT-plain"

// wordsOf gives the words of a template in which every place has a plain name.
func wordsOf(template string, placeOptions []rules.Option) []string {
	words := strings.Fields(anyPlaceholder.ReplaceAllString(template, plainInput))
	var before, after []string
	for _, option := range placeOptions {
		if option.Position == rules.BeforeSubcommand {
			before = append(before, option.Name, plainInput)
		} else {
			after = append(after, option.Name, plainInput)
		}
	}
	return slices.Concat(words[:1], before, words[1:], after)
}

// inSingleQuotes writes a text so that a shell gives exactly this text.
func inSingleQuotes(text string) string {
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}

// In hostilePlaces, NAME stands for every place that a name can come from. Its
// answer is that of a plain name, with a placeholder where the text would be copied.
var hostilePlaces = []struct{ command, copied, placeholder string }{
	{"gh repo archive 'NAME'", "NAME", "<repository>"},
	{"gh repo archive 'octo/NAME'", "octo/NAME", "<repository>"},
	{"gh repo archive 'NAME/demo'", "NAME/demo", "<repository>"},
	{kms + "--key-id 'NAME'", "NAME", "<key>"},
	{kms + "--key-id='NAME'", "NAME", "<key>"},
	{"aws s3 rm 's3://NAME/a'", "NAME", "<bucket>"},
	{"aws s3 rm 's3://b/NAME'", "NAME", "<key>"},
	{s3Object + " --region 'NAME'", "NAME", "<region>"},
	{s3Object + " --profile='NAME'", "NAME", "<profile>"},
	{"aws sqs purge-queue --queue-url 'https://NAME'", "NAME", ""},
	{"aws secretsmanager delete-secret --secret-id 'NAME'", "NAME", "<secret>"},
	{"aws dynamodb delete-table --table-name 'NAME'", "NAME", "<table>"},
	{"aws rds delete-db-instance --final-db-snapshot-identifier last --db-instance-identifier 'NAME'", "NAME", "<instance>"},
	{"aws rds delete-db-instance --db-instance-identifier orders --final-db-snapshot-identifier='NAME'", "NAME", "<snapshot>"},
	{"aws ec2 delete-volume --volume-id 'NAME'", "NAME", "<volume-id>"},
	{"aws ec2 delete-snapshot --snapshot-id='NAME'", "NAME", "<snapshot-id>"},
	{"aws ec2 deregister-image --image-id 'NAME'", "NAME", "<image-id>"},
	{"aws ec2 deregister-image --delete-associated-snapshots --image-id='NAME'", "NAME", "<image-id>"},
	{"aws organizations close-account --account-id 'NAME'", "NAME", "<account-id>"},
	{"aws logs delete-log-group --log-group-name 'NAME'", "NAME", ""},
	{"docker volume rm 'NAME'", "NAME", ""},
	{"gh repo delete 'octo/NAME'", "octo/NAME", "<repository>"},
	{"git branch -D 'NAME'", "NAME", "<branch>"},
	{"git branch -D 'fix/NAME'", "fix/NAME", "<branch>"},
	{"git push -f 'NAME' main", "NAME", "<remote>"},
	{"git push -f 'https://NAME/r.git'", "https://NAME/r.git", "<remote>"},
	{"git push --force-with-lease 'NAME'", "NAME", "<remote>"},
	{"git -C 'NAME' push -f origin main", "NAME", "<folder>"},
	{"git -C 'NAME' branch -D topic", "NAME", "<folder>"},
	{"git -C 'NAME' reset --hard HEAD~3", "NAME", "<folder>"},
	{"git reset --hard 'NAME'", "NAME", ""},
	{"npm unpublish 'NAME'", "NAME", ""},
	{"rm -rf 'NAME'", "NAME", ""},
	{"kubectl delete ns 'NAME'", "NAME", ""},
	{"kubectl delete pvc 'NAME'", "NAME", ""},
	{"kubectl -n 'NAME' delete pvc data", "NAME", "<namespace>"},
	{"kubectl delete pvc data --server='NAME'", "NAME", "<server>"},
	{"helm uninstall 'NAME' --keep-history", "NAME", "<release>"},
	{"helm uninstall web --keep-history --kube-context 'NAME'", "NAME", "<kube-context>"},
	{"terraform state rm 'NAME'", "NAME", ""},
	{"terraform destroy -target='NAME'", "NAME", ""},
	{"gcloud projects delete 'NAME'", "NAME", "<project>"},
	{"gcloud projects delete my-project --impersonate-service-account 'NAME'", "NAME", "<impersonate-service-account>"},
	{"gcloud secrets delete 'NAME'", "NAME", ""},
	{"gcloud iam service-accounts delete 'NAME'", "NAME", "<account>"},
	{"gcloud storage rm 'gs://photos/NAME'", "gs://photos/NAME", "<object>"},
	{"gcloud storage rm gs://photos/a.jpg --project='NAME'", "NAME", "<project>"},
	{"gcloud kms keys versions destroy 'NAME' --key web --keyring prod --location global", "NAME", "<version>"},
	{"gcloud kms keys versions destroy 1 --key 'NAME' --keyring prod --location global", "NAME", "<key>"},
	{"gcloud kms keys versions destroy 1 --key web --keyring='NAME' --location global", "NAME", "<keyring>"},
	{"gcloud kms keys versions destroy 1 --key web --keyring prod --location 'NAME'", "NAME", "<location>"},
	{"gcloud sql instances delete 'NAME' --enable-final-backup", "NAME", "<instance>"},
	{"bq rm -t 'NAME'", "NAME", "<table>"},
	{"bq rm -t 'main:NAME'", "main:NAME", "<table>"},
	{"bq rm -r -f 'NAME'", "NAME", "<dataset>"},
	{"bq --project_id 'NAME' rm -t shop.orders", "NAME", "<project>"},
	{"bq --location='NAME' rm -r shop", "NAME", "<location>"},
	{"az keyvault delete --name 'NAME'", "NAME", "<vault>"},
	{"az keyvault secret delete --vault-name 'NAME' --name db", "NAME", "<vault>"},
	{"az keyvault secret delete --vault-name prod --name='NAME'", "NAME", "<secret>"},
	{"az keyvault delete --name prod --subscription='NAME'", "NAME", "<subscription>"},
	{"az group delete --name 'NAME'", "NAME", ""},
	{"az ad app delete --id 'NAME'", "NAME", ""},
	{"railway volume delete --volume 'NAME'", "NAME", ""},
	{"railway volumes rm -v data --project='NAME'", "NAME", ""},
}

var hostileNames = []string{
	"x;>proof", "x$(>proof)", "x`>proof`", "x y", "x'y", `x"y`, "x\ny", "x\\", "x|y", "x&", "x>proof", "x<y", "x*", "x\x1b[2J", "x\u202ey", "x\xff", "x#", "~x", "x=y", "é",
}

// signsNotCoveredBy gives the signs of the rule for a call that has no option
// before the subcommand.
func signsNotCoveredBy(call string) string {
	for _, rule := range rules.Shipped().All() {
		if strings.HasPrefix(call, rule.CommandName+" ") {
			return rule.Things.SignsNotCovered
		}
	}
	return ""
}

func TestHostileNamesNeverGetIntoACommand(t *testing.T) {
	const plainName = "zz-plain-zz"
	for _, place := range hostilePlaces {
		sample := onlyResult(t, askShipped(strings.ReplaceAll(place.command, "NAME", plainName), nil))
		var want []string
		for _, command := range commandsOf(sample) {
			want = append(want, strings.ReplaceAll(command, strings.ReplaceAll(place.copied, "NAME", plainName), place.placeholder))
		}
		for _, name := range hostileNames {
			quoted := strings.TrimSuffix(strings.TrimPrefix(inSingleQuotes(name), "'"), "'")
			command := strings.ReplaceAll(place.command, "NAME", quoted)
			got := onlyResult(t, askShipped(command, nil))
			// A name with a sign that the rule does not cover gets no command at all.
			hasSign := strings.ContainsAny(name, signsNotCoveredBy(command))
			if hasSign && signProblem(got, strings.ReplaceAll(place.copied, "NAME", name)) == "" {
				continue
			}
			if got.Verdict != sample.Verdict || got.Reason != sample.Reason || !slices.Equal(commandsOf(got), want) {
				t.Errorf("%q: got %v %q with %q\nwant %v %q with %q",
					command, got.Verdict, got.Reason, commandsOf(got), sample.Verdict, sample.Reason, want)
			}
		}
	}
}

func TestAHostileNameAmongOthersOrWithAVariable(t *testing.T) {
	for command, want := range map[string][]string{
		"demo delete week/a 'week/b;>proof' week/c": {"demo restore week/a", "demo restore <thing>", "demo restore week/c"},
		`demo drop "a$X;touch proof"`:               {"demo restore <thing>"},
		`demo -C "$X;touch proof" delete week/a`:    {"demo -C <folder> restore week/a"},
		`demo delete week/a --place 'x;>proof'`:     {"demo restore week/a --place <place>"},
	} {
		got := onlyResult(t, askSecond(command, nil))
		if got.Verdict != Until || !slices.Equal(commandsOf(got), want) {
			t.Errorf("%s: got %v with %q, want %q", command, got.Verdict, commandsOf(got), want)
		}
	}
}

func TestANameNeverBecomesAnOption(t *testing.T) {
	const deleteObject = "aws s3api delete-object --bucket b --key "
	for command, want := range map[string]string{
		"aws s3 rm s3://b/--version-id":             deleteObject + "<key> --version-id <delete-marker-version>",
		"aws s3 rm s3://b/a --region=-x":            deleteObject + "a --version-id <delete-marker-version> --region <region>",
		"aws kms schedule-key-deletion --key-id=-x": "aws kms cancel-key-deletion --key-id <key>",
		"gh repo archive octo/-x":                   "gh repo unarchive octo/-x", // the word does not start with -
		"demo delete a/--force":                     "demo restore a <name> --as slow",
		"demo delete a/b --site=-x":                 "demo restore a b --as slow --site <site>",
	} {
		ask := askShipped
		if strings.HasPrefix(command, "demo") {
			ask = askDemo
		}
		if got := onlyResult(t, ask(command, nil)); got.UndoSteps[0].Command != want {
			t.Errorf("%q: got %q, want %q", command, got.UndoSteps[0].Command, want)
		}
	}
}

// The AWS CLI puts the content of a file or a page in the place of such a value.
func TestValuesThatAWSReplacesNeverGetIntoACommand(t *testing.T) {
	const kms = "aws kms schedule-key-deletion --key-id"
	for _, value := range []string{"file:///etc/hosts", "fileb:///etc/hosts", "http://example.com/x", "https://example.com/x"} {
		for _, command := range []string{
			"aws s3 rm s3://my-bucket/" + value,
			kms + " " + value, kms + "=" + value,
			s3Object + " --region " + value, s3Object + " --region=" + value,
			s3Object + " --profile " + value, s3Object + " --profile=" + value,
			kms + " 1234 --region " + value, kms + " 1234 --region=" + value,
			kms + " 1234 --profile " + value, kms + " 1234 --profile=" + value,
		} {
			want := Until
			if strings.HasPrefix(command, "aws s3 ") {
				want = If
			}
			got := onlyResult(t, askShipped(command, nil))
			if got.Verdict != want || !regexp.MustCompile("<(key|region|profile)>").MatchString(got.UndoSteps[0].Command) {
				t.Errorf("%s: got %v %q", command, got.Verdict, got.Reason)
			}
			for _, shown := range commandsOf(got) {
				if strings.Contains(shown, "://") {
					t.Errorf("%s: got %q", command, shown)
				}
			}
		}
	}
}

func TestValuesThatAWSTakesAsTheyAre(t *testing.T) {
	for _, key := range []string{"a/file://x", "a/https://x", "file.txt", "files/x", "file:/x", "http"} {
		got := onlyResult(t, askShipped("aws s3 rm s3://b/"+key, nil))
		want := "aws s3api delete-object --bucket b --key " + key + " --version-id <delete-marker-version>"
		if got.Verdict != If || !slices.Contains(commandsOf(got), want) {
			t.Errorf("%s: got %v %q with %q", key, got.Verdict, got.Reason, commandsOf(got))
		}
	}
	// This address fills no command.
	if got := onlyResult(t, askShipped("aws sqs purge-queue --queue-url https://sqs.example/orders", nil)); got.Verdict != No {
		t.Errorf("the address of a queue: got %v %q", got.Verdict, got.Reason)
	}
	// Other tools do not replace anything.
	got := onlyResult(t, askDemo("demo delete a/b --site file:///x", nil))
	if want := "demo restore a b --as slow --site file:///x"; !slices.Contains(commandsOf(got), want) {
		t.Errorf("another tool: got %v %q with %q", got.Verdict, got.Reason, commandsOf(got))
	}
}

func TestValuesOfOptionsAndStepsByHand(t *testing.T) {
	got := onlyResult(t, askDemo("demo delete a/b --site north", nil)).UndoSteps
	want := []Shown{{Command: "demo restore a b --as slow --site north"}, {Text: "confirm it on the settings page"}}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}
}
