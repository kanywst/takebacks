package cli

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/demo"
	"github.com/kanywst/takebacks/internal/rules"
)

var shippedCommands = []string{
	archive, "gh repo archive --yes", kmsWeek,
	"aws s3 rm s3://my-bucket/report.csv --region eu-west-1 --profile prod",
	"aws sqs purge-queue --queue-url=https://sqs.example/orders",
	"aws secretsmanager delete-secret --secret-id prod/db --recovery-window-in-days 7", "aws s3 rb s3://my-bucket --force",
	"aws dynamodb delete-table --table-name orders --region eu-west-1",
	"aws rds delete-db-instance --db-instance-identifier orders --final-db-snapshot-identifier last",
	"aws rds delete-db-instance --db-instance-identifier orders --skip-final-snapshot --no-delete-automated-backups",
	"aws ec2 terminate-instances --instance-ids i-1234567890abcdef0", "aws cognito-idp delete-user-pool --user-pool-id us-west-2_aaaaaaaaa",
	"aws ec2 delete-volume --volume-id vol-1 --region eu-west-1", "aws ec2 delete-snapshot --snapshot-id=snap-1",
	"aws ec2 deregister-image --image-id ami-1", "aws ec2 deregister-image --delete-associated-snapshots --image-id ami-1 --profile prod",
	"aws logs delete-log-group --log-group-name /aws/lambda/x", "aws organizations close-account --account-id 123456789012",
	"sudo docker volume rm -f pgdata",
	"docker compose down --volumes --timeout 5",
	"gh repo delete octo/demo --yes",
	"git -C ../site reset --hard HEAD~3", "git branch -D topic", "git clean -fdx", "git stash drop stash@{1}", "git stash clear",
	"git push --force origin main", "git push --force-with-lease",
	"npm unpublish @octo/demo@1.0.0", "rm -rf build",
	"kubectl delete namespace web", "kubectl delete namespaces web --wait", "kubectl delete ns web db --context prod",
	"kubectl -n prod delete pvc data", "kubectl delete persistentvolumeclaim data", "kubectl delete persistentvolumeclaims data logs",
	"helm uninstall web --keep-history -n prod",
	"terraform state rm -lock=true aws_instance.web", "terraform destroy -auto-approve",
	"gcloud projects delete my-project --quiet --account ci@example.com", "gcloud secrets delete projects/my-project/secrets/db --location europe-west1",
	"az keyvault delete -n prod --subscription main", "az keyvault secret delete --vault-name prod --name db",
	"az group delete -g web -f Microsoft.Compute/virtualMachines --yes",
	deleteAccount + " --quiet", "gcloud storage rm gs://photos/a.jpg gs://photos/b.jpg --project main",
	destroyVersion + ofTheKey, "gcloud sql instances delete orders --enable-final-backup --final-backup-retention-days 7", deleteInstance,
	deleteTable, "bq --location=EU rm -r -f shop",
	deleteApp + " --only-show-errors", deleteRailwayVolume + " --yes --environment production",
	"railway volume remove -v data", "railway volume rm --volume data -p shop", "railway volumes delete -v data", "railway volumes remove --volume=data",
	"railway volumes rm -v data -s db --json",
}

// watch crashes the test when one input takes longer than a second. Without it,
// Go passes over an input that never ends.
func watch() (stop func() bool) {
	return time.AfterFunc(time.Second, func() { panic("one input took longer than 1 second") }).Stop
}

// placeholders are all that the rules have, first those of the shipped ones.
// Nothing else may stand in angle brackets.
var placeholders = []string{
	"<bucket>", "<key>", "<repository>", "<region>", "<profile>", "<delete-marker-version>",
	"<secret>", "<table>", "<backup-arn>", "<instance>", "<snapshot>", "<resource-id>", "<account-id>",
	"<volume-id>", "<snapshot-id>", "<image-id>", "<rule-id>",
	"<branch>", "<last-commit>", "<commit-from-the-reflog>", "<remote>", "<old-commit>",
	"<release>", "<revision>", "<backup-file>", "<namespace>", "<context>", "<cluster>", "<kubeconfig>", "<server>", "<user>",
	"<as>", "<as-group>", "<as-uid>", "<kube-context>", "<kube-apiserver>", "<kube-as-user>", "<kube-as-group>", "<kube-ca-file>",
	"<kube-tls-server-name>",
	"<project>", "<account>", "<impersonate-service-account>", "<configuration>", "<vault>", "<subscription>",
	"<unique-id>", "<object>", "<version>", "<keyring>", "<location>", "<backup-name>", "<new-instance>", "<time-before>", "<new-table>", "<dataset>",
	"<thing>", "<copy>", "<kind>", "<name>", "<mode>", "<folder>", "<place>", "<site>", "<shelf>",
}

// checkCommands looks at every command in an output. Apart from the places that a
// person fills in, it may have only plain names.
func checkCommands(t testing.TB, output string) {
	t.Helper()
	for line := range strings.Lines(output) {
		line = strings.TrimSuffix(line, "\n")
		if !isCommandOrLink(line) || strings.HasPrefix(line[10:], "https:") {
			continue
		}
		if problem := problemOfCommand(line[10:]); problem != "" {
			t.Errorf("%s: %q", problem, line)
		}
	}
}

// problemOfCommand looks at the words as a shell would see them. It takes what
// follows a placeholder for the name of a file to write to, so nothing from the
// input may stand there.
func problemOfCommand(command string) string {
	const plain = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789._-/:@ "
	// The undo of git push has this text directly behind its placeholder. Without
	// the file "old-commit", a shell opens nothing for it.
	if start, isPush := strings.CutSuffix(command, " <old-commit>:refs/heads/rescue"); isPush {
		command = start + " <old-commit>"
	}
	// The undo of bq rm has the time directly behind the table, and then another
	// placeholder. No shell reads a > and a < in a row, so it starts nothing.
	if start, isCopy := strings.CutSuffix(command, "@<time-before> <new-table>"); isCopy {
		command = start + " <new-table>"
	}
	for _, name := range placeholders {
		command = strings.ReplaceAll(command, name, "\x00")
	}
	// These three are the only words with a sign that the rules have themselves.
	withoutRules := strings.NewReplacer(
		"\x00", "", " --untracked-files=all", "", " --ignore-submodules=none", "", " --format=prettyjson", "",
	).Replace(command)
	if strings.Trim(withoutRules, plain) != "" {
		return "a command has more than plain names"
	}
	for _, piece := range strings.Split(command, "\x00")[1:] {
		next, _, _ := strings.Cut(strings.TrimSpace(piece), " ")
		// These come from the rules, after an option that stands before them.
		isOfRule := strings.HasPrefix(next, "-") || slices.Contains([]string{
			"", "restore", "describe", "jobs", "reflog", "branch", "status", "show", "fsck", "config", "ls-remote", "push", "cp",
		}, next)
		if !isOfRule {
			return "a name follows a placeholder"
		}
	}
	return ""
}

func TestCommandsThatMustNotBeShown(t *testing.T) {
	for command, isGood := range map[string]bool{
		"demo restore a --as slow":                  true,
		"demo restore <kind> <name> --as slow":      true,
		"aws s3api x --bucket <bucket> --key <key>": true,
		"demo -C <folder> restore a":                true,
		"demo restore <name> x":                     false,
		"demo restore <kind> x --as slow":           false,
		"demo restore <other>":                      false,
		"demo restore a;b":                          false,
		"demo restore $X":                           false,
		"demo restore a>b":                          false,
		"demo restore a=b":                          false,
		"demo restore a --as=slow":                  false,
		"git status --short --untracked-files=all":  true,
		"git status --short --untracked-files=no":   false,
		"git -C <folder> ls-remote <remote>":        true,

		"git push origin <old-commit>:refs/heads/rescue":               true,
		"git push <remote> <old-commit>:refs/heads/rescue":             true,
		"git -C <folder> push <remote> <old-commit>:refs/heads/rescue": true,
		"git push <remote> <old-commit>:refs/heads/main":               false,
		"git push <remote> <old-commit>:refs/heads/rescue-main":        false,
		"git push <remote> <old-commit>:refs/heads/rescue main":        false,
		"git push <remote>:refs/heads/rescue":                          false,
		"git push <remote> main":                                       false,
		"git push origin +<old-commit>:refs/heads/rescue":              false,

		"bq cp --no_clobber shop.orders@<time-before> <new-table>":                    true,
		"bq --project_id <project> cp --no_clobber <table>@<time-before> <new-table>": true,
		"bq cp --no_clobber shop.orders@<time-before> shop.new":                       false,
		"bq cp --no_clobber shop.orders@<time-before> <new-table> x":                  false,
		"bq cp --no_clobber <new-table> shop.orders@<time-before>":                    false,
		"bq cp --no_clobber shop.orders<time-before> shop.new":                        false,
		"bq show --format=prettyjson shop.orders":                                     true,
		"bq --location <location> show --format=prettyjson <dataset>":                 true,
		"bq show --format=json shop.orders":                                           false,
		"bq show --format=prettyjson=x shop.orders":                                   false,
	} {
		if got := problemOfCommand(command); (got == "") != isGood {
			t.Errorf("%s: got %q", command, got)
		}
	}
}

func FuzzCommandText(f *testing.F) {
	for _, command := range shippedCommands {
		f.Add([]byte(command))
		f.Add([]byte(command + ` "$X" 'a b' \$ ${X:-$(y)} $@ * [a] {b,c} ~`))
	}
	for _, text := range []string{
		"a && b", "a | b", "a > b", "for a in b", "a &", "A=b c", "'a", "if a", "/tmp/rm x", "$CMD", "a \\\n b", "\x1b[2J", "a\xffb \u202e", "\n\n;", "",
	} {
		f.Add([]byte(text))
	}
	f.Fuzz(func(t *testing.T, text []byte) {
		defer watch()()
		r := piped(string(text)).runBoth(t)
		noCommand := strings.Trim(string(text), " \t\r\n") == "" || len(text) > 65536
		if (r.code == 2) != noCommand || r.code == 1 {
			t.Errorf("%q: got exit code %d", text, r.code)
		}
		checkCommands(t, r.stdout)
	})
}

// openCommands have up to three places, each marked with a %.
var openCommands = []struct {
	catalogue func() rules.Catalogue
	command   string
}{
	{rules.Shipped, "gh repo archive %"},
	{rules.Shipped, "gh repo archive % --yes %"},
	{rules.Shipped, "aws kms schedule-key-deletion --key-id % --pending-window-in-days % --region %"},
	{rules.Shipped, "aws --profile % kms schedule-key-deletion --key-id=%"},
	{rules.Shipped, "aws s3 rm s3://%/% --region %"},
	{rules.Shipped, "aws s3 rm % %"},
	{rules.Shipped, "aws sqs purge-queue --queue-url % %"},
	{rules.Shipped, "aws secretsmanager delete-secret --secret-id % --recovery-window-in-days % %"},
	{rules.Shipped, "aws dynamodb delete-table --table-name % --profile=% %"},
	{rules.Shipped, "aws rds delete-db-instance --db-instance-identifier % --final-db-snapshot-identifier % %"},
	{rules.Shipped, "aws rds delete-db-instance --skip-final-snapshot --no-delete-automated-backups --db-instance-identifier=% %"},
	{rules.Shipped, "aws ec2 terminate-instances --instance-ids % --region % %"},
	{rules.Shipped, "aws ec2 delete-volume --volume-id % --profile % %"},
	{rules.Shipped, "aws ec2 delete-snapshot --snapshot-id=% --region % %"},
	{rules.Shipped, "aws ec2 deregister-image --image-id % % %"},
	{rules.Shipped, "aws ec2 deregister-image --delete-associated-snapshots --image-id % --region % %"},
	{rules.Shipped, "aws organizations close-account --account-id % %"},
	{rules.Shipped, "docker volume rm % % %"},
	{rules.Shipped, "sudo docker volume rm -f -- % %"},
	{rules.Shipped, "docker compose down --volumes --rmi % %"},
	{rules.Shipped, "gh repo delete % %"},
	{rules.Shipped, "git -C % branch -D % %"},
	{rules.Shipped, "git -C % clean -f -e % %"},
	{rules.Shipped, "git -C % reset --hard % %"},
	{rules.Shipped, "git -C % stash clear %"},
	{rules.Shipped, "git -C % stash drop % %"},
	{rules.Shipped, "git push -f % % %"},
	{rules.Shipped, "git -C % push --force-with-lease % %"},
	{rules.Shipped, "git push -f https://%@% ma%"},
	{rules.Shipped, "git push --force % :%"},
	{rules.Shipped, "git push --force % +%"},
	{rules.Shipped, "git push --force % %*"},
	{rules.Shipped, "git push --force % %^"},
	{rules.Shipped, "git push --force % %~"},
	{rules.Shipped, "npm unpublish @%/% %"},
	{rules.Shipped, "rm -rf % %"},
	{rules.Shipped, "kubectl delete ns % --context % %"},
	{rules.Shipped, "kubectl -n % delete pvc % --as=%"},
	{rules.Shipped, "kubectl delete persistentvolumeclaim % --server % %"},
	{rules.Shipped, "kubectl delete persistentvolumeclaims % % --kubeconfig=%"},
	{rules.Shipped, "helm uninstall % %"},
	{rules.Shipped, "helm uninstall --keep-history % % -n %"},
	{rules.Shipped, "helm uninstall % --kube-context=% --keep-history --cascade %"},
	{rules.Shipped, "terraform state rm % -var % %"},
	{rules.Shipped, "terraform destroy -target % -lock=% %"},
	{rules.Shipped, "gcloud projects delete % --configuration=% %"},
	{rules.Shipped, "gcloud projects delete % --impersonate-service-account % --project %"},
	{rules.Shipped, "gcloud secrets delete projects/%/secrets/% --location %"},
	{rules.Shipped, "gcloud iam service-accounts delete % --account=% %"},
	{rules.Shipped, "gcloud storage rm gs://%/% %"},
	{rules.Shipped, "gcloud storage rm gs://photos/% % --project %"},
	{rules.Shipped, "gcloud kms keys versions destroy % --key % --keyring prod --location=%"},
	{rules.Shipped, "gcloud kms keys versions destroy 1 --key web --location global --keyring % % %"},
	{rules.Shipped, "gcloud sql instances delete % --enable-final-backup --final-backup-retention-days % %"},
	{rules.Shipped, "gcloud sql instances delete % --final-backup-description % %"},
	{rules.Shipped, "bq rm -f -t % %"},
	{rules.Shipped, "bq --project_id=% rm -t %.%"},
	{rules.Shipped, "bq --location % rm -r %:%"},
	{rules.Shipped, "bq rm % % %"},
	{rules.Shipped, "az keyvault delete -n % --subscription % %"},
	{rules.Shipped, "az keyvault secret delete --vault-name % --name=% %"},
	{rules.Shipped, "az keyvault secret delete --name % %"},
	{rules.Shipped, "az group delete -g % -f % %"},
	{rules.Shipped, "az ad app delete --id % --query % %"},
	{rules.Shipped, "railway volume delete --volume % --project % %"},
	{rules.Shipped, "railway volumes rm -v % --environment=% --2fa-code %"},
	{demo.First, "demo delete %/% --mode %"},
	{demo.First, "demo delete setup/% -m% --site %"},
	{demo.First, "demo delete every thing %"},
	{demo.Second, "demo delete % % %"},
	{demo.Second, "demo delete week/% never/% setup/%"},
	{demo.Second, "demo -C % delete cleanup/% --place %"},
	{demo.Second, "demo delete -- today/% range/% %"},
	{demo.Second, "demo drop % %"},
	{demo.Second, "demo wipe -- %"},
	{demo.Second, "demo close % --mode %"},
	{demo.Second, "demo seal % --mode=%"},
	{demo.Second, "demo keep % --mode %"},
	{demo.Second, "demo expire --name % --days % %"},
	{demo.Second, "demo clear % % %"},
	{demo.Second, "demo -C % clear % lamp --place %"},
	{demo.Second, "demo clear https://%@% lamp:%"},
	{demo.Second, "demo clear https://%@% lamp %"},
}

// ago are the moments that a random command is asked for, "" for none.
var ago = []string{"", "2h", "8d", "31d", "400d"}

func FuzzNamesAndValues(f *testing.F) {
	// A uint8 would be too small for every command at every moment.
	for i := range len(openCommands) * len(ago) {
		f.Add(uint16(i), "a", "7", "eu-west-1")
	}
	for i := range openCommands {
		f.Add(uint16(i), `"$X"`, `"${Y:-7}"`, `"$Z"`)
		f.Add(uint16(i), "$X", "pg*", "{a,b}")
		f.Add(uint16(i), `"$@"`, "'a b;c>d'", "file:///x")
		f.Add(uint16(i), "a\xffb", "\x1b[2J\u202e", "''")
		f.Add(uint16(i), "~/x", `"a$X"`, "slow -x")
	}
	f.Fuzz(func(t *testing.T, number uint16, first, second, third string) {
		defer watch()()
		open := openCommands[int(number)%len(openCommands)]
		text := open.command
		for _, word := range []string{first, second, third} {
			before, after, _ := strings.Cut(text, "%")
			text = before + strings.ReplaceAll(word, "%", "") + after
		}
		var arguments []string
		if ran := ago[int(number)/len(openCommands)%len(ago)]; ran != "" {
			arguments = []string{"--ran", ran}
		}
		parts := shippedSteps()
		parts.rules = open.catalogue
		r := piped(text, arguments...).runBothWith(t, parts)
		if r.code == 1 || (r.code == 2) != (len(text) > 65536) {
			t.Errorf("%q: got exit code %d", text, r.code)
		}
		checkCommands(t, r.stdout)
	})
}

// syntax can never be a part of one plain command, whatever plain words stand
// around it.
var syntax = []string{
	" && x", " || x", " ; x", "\nx", " | x", " |& x", " > x", " >> x", " 2> x", " < x", " << x", " <<< x", " <(x)", " &> x",
	" & ", " & x", " $(x)", " `x`", " \"$(x)\"", " ${x:-$(x)}", " 'x", " \"x", " (x)", " $((1))", " $'x'", " #x", " ${x", " ;; x",
}

func FuzzRefusedText(f *testing.F) {
	for i := range syntax {
		f.Add(uint8(i), uint8(i), "a", "b c")
	}
	f.Fuzz(func(t *testing.T, command, piece uint8, before, after string) {
		defer watch()()
		text := shippedCommands[int(command)%len(shippedCommands)] + " " + plainWords(before) +
			syntax[int(piece)%len(syntax)] + plainWords(after)
		if r := piped(text).run(t); r.code != 5 {
			t.Errorf("%q: got exit code %d, %q", text, r.code, firstLine(r.stdout))
		}
	})
}

// plainWords keeps only what no shell gives a meaning to.
func plainWords(text string) string {
	return strings.Map(func(r rune) rune {
		if r == ' ' || r == '-' || 'a' <= r && r <= 'z' || '0' <= r && r <= '9' {
			return r
		}
		return -1
	}, text[:min(len(text), 1000)])
}

func FuzzRan(f *testing.F) {
	for _, value := range []string{
		"2h", "1d12h", "7d1h", "0m", "36500d", "yesterday", "2026-12-26T03:10", "2026-12-26T03:10:00Z", "2026-12-25T13:10-05:00", "2026-02-30T00:00", "",
	} {
		f.Add(value)
	}
	f.Fuzz(func(t *testing.T, value string) {
		if strings.Contains(value, "\x00") {
			t.Skip("no system hands over an argument with a zero byte")
		}
		defer watch()()
		for _, zone := range []string{"Asia/Tokyo", "Europe/Berlin", "Pacific/Apia"} {
			r := inZone(t, zone, "2026-12-26T05:10:00+09:00", kmsWeek, "--ran="+value).run(t)
			if r.code != 0 && r.code != 4 && r.code != 5 && r.code != 2 {
				t.Errorf("%q: got exit code %d", value, r.code)
			}
			if r.code == 5 && !strings.HasPrefix(r.stdout, "DON'T KNOW it may be over, or last until ") {
				t.Errorf("%q: got %q", value, firstLine(r.stdout))
			}
			if r.code == 0 && !strings.HasPrefix(r.stdout, "UNTIL ") {
				t.Errorf("%q: got %q", value, firstLine(r.stdout))
			}
		}
	})
}

func FuzzArguments(f *testing.F) {
	for _, arguments := range []string{
		"", archive, archive + "\x00--ran\x002h", "--help", "-h", "--version", "--help\x00--help", "--list", "--list\x00--json", "--ran", "--rna", "--ran=\x00a", "aws\x00s3\x00rm\x00--fast", "-", "--",
	} {
		f.Add(arguments)
	}
	f.Fuzz(func(t *testing.T, joined string) {
		defer watch()()
		var arguments []string
		if joined != "" {
			arguments = strings.Split(joined, "\x00")
			arguments = arguments[:min(len(arguments), 10)]
		}
		r := call(arguments...).run(t)
		if r.code == 1 {
			t.Errorf("%q: got exit code 1", arguments)
		}
		onlyText := len(arguments) == 1 && slices.Contains([]string{"--help", "-h", "--version", "--list"}, arguments[0])
		if r.code == 0 && !onlyText && !strings.HasPrefix(r.stdout, "YES ") && !strings.HasPrefix(r.stdout, "UNTIL ") {
			t.Errorf("%q: exit code 0 for %q", arguments, firstLine(r.stdout))
		}
		if !onlyText {
			checkCommands(t, r.stdout)
		}
	})
}
