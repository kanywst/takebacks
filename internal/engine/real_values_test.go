package engine

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/rules"
)

// realValue is what an open word may turn out to be. It is written here by hand
// and does not come from the code that lists the cases.
type realValue struct {
	ofCase string
	text   string // can be several words, or none
	// stoppedBy is set when the command with it fails or acts in a place that the
	// rule does not speak about. Then it is left out, but only for this reason.
	stoppedBy Reason
}

// openCall is a command in which VALUE stands for an open word.
type openCall struct {
	catalogue, rule, call string
	open                  []string // all of them can be each of the values
	values                []realValue
}

// canBeStopped are the reasons for which a real value may be left out.
var canBeStopped = []Reason{ValueNotAccepted, Incomplete, RepeatedOption, PlaceOption, UnexpectedWord}

func openCalls() []openCall {
	const kmsRule, wait = "aws kms schedule-key-deletion", " --pending-window-in-days "
	oneKey := []realValue{
		{"any other key", "1234", ""},
		{"any other key", "arn:aws:kms:eu:1:key/1234", ""},
		{"any other key", "file:///x", ""},
		{"a multi-Region key", "mrk-1234", ""},
		{"a multi-Region key", "arn:aws:kms:eu:1:key/mrk-1", ""},
		{"any other key", "alias/a", ValueNotAccepted},
		{"any other key", "''", Incomplete},
	}
	modes := func(words ...string) []realValue {
		all := []realValue{{words[0], "other", ValueNotAccepted}, {words[0], "''", Incomplete}}
		for _, word := range words {
			all = append(all, realValue{word, word, ""})
		}
		return all
	}
	kinds := []realValue{
		{"never", "never/a", ""}, {"gone", "gone/a", ""}, {"chance", "chance/a", ""}, {"fine", "fine/a", ""}, {"week", "week/a", ""},
		{"setup", "setup/a", ""}, {"no kind that is known", "other/a", ""}, {"never", "a", ValueNotAccepted},
	}
	quoted, single := []string{`"$X"`, `"${X:-a}"`}, []string{"$X", `"$@"`, "*", "{a,b}", `"$X"`}
	namespaces := func(name string) openCall {
		return openCall{"shipped", name, name + " VALUE", single, []realValue{
			{"namespaces", "a", ""}, {"namespaces", "a b", ""}, {"namespaces", "", Incomplete}, {"namespaces", "a/b", ValueNotAccepted},
			{"namespaces", "a --namespace x --context x --cluster x --user x --kubeconfig x --server x", ""},
			{"namespaces", "a --as x --as-group x --as-uid x", ""},
			{"namespaces", "a --timeout 1m --output name --grace-period 0 --request-timeout 1m --cache-dir x", ""},
			{"namespaces", "a --ignore-not-found --wait --interactive --now --disable-compression", ""},
			{"namespaces", "a --match-server-version --warnings-as-errors", ""},
		}}
	}
	// aws makes the call for a rule of one thing that has only one case.
	aws := func(command, option, name string, more ...realValue) openCall {
		values := append([]realValue{
			{"a name", name, ""}, {"a name", "", Incomplete}, {"a name", name + " b", UnexpectedWord},
			{"a name", name + " --region x --output json", ""}, {"a name", name + " --profile x --color on --debug --no-cli-pager", ""},
			{"a name", name + " --endpoint-url https://x", PlaceOption}, {"a name", name + " " + option + " b", RepeatedOption},
		}, more...)
		return openCall{"shipped", command, command + " " + option + " VALUE", single, values}
	}
	const (
		secretRule = "aws secretsmanager delete-secret"
		rdsRule    = "aws rds delete-db-instance"
		window     = " --recovery-window-in-days "
	)
	// google and azure make the call for a rule with the options of the tool. One
	// value has at most one place that the commands carry over.
	google := func(command string, more ...realValue) openCall {
		return openCall{"shipped", command, command + " VALUE", single, append([]realValue{
			{"a name", "a", ""}, {"a name", "", Incomplete}, {"a name", "a b", UnexpectedWord}, {"a name", "a:b", ValueNotAccepted},
			{"a name", "a --account x", ""}, {"a name", "a --impersonate-service-account x", ""}, {"a name", "a --configuration x", ""},
			{"a name", "a --project x", ""}, {"a name", "a --billing-project x --verbosity error --format json --flatten x", ""},
			{"a name", "a --quiet --log-http --user-output-enabled --no-user-output-enabled", ""},
		}, more...)}
	}
	azure := func(rule, call string, more ...realValue) openCall {
		return openCall{"shipped", rule, call + " --name VALUE", single, append([]realValue{
			{"a name", "a", ""}, {"a name", "", Incomplete}, {"a name", "a b", UnexpectedWord}, {"a name", "a --name b", RepeatedOption},
			{"a name", "a --subscription x", ""}, {"a name", "a --output json --query x --change-reference x", ""},
			{"a name", "a --debug --verbose --only-show-errors --acquire-policy-token", ""},
		}, more...)}
	}
	volumes := func(name string) openCall {
		return openCall{"shipped", name, name + " --volume VALUE", single, []realValue{
			{"a volume", "a", ""}, {"a volume", "", Incomplete}, {"a volume", "a b", UnexpectedWord}, {"a volume", "a --volume b", RepeatedOption},
			{"a volume", "a --project x --environment x --service x --yes --json", ""},
		}}
	}
	return []openCall{
		volumes("railway volume delete"),
		volumes("railway volume remove"),
		volumes("railway volume rm"),
		volumes("railway volumes delete"),
		volumes("railway volumes remove"),
		volumes("railway volumes rm"),
		{"shipped", "az ad app delete", "az ad app delete --id VALUE", single, []realValue{
			{"an app", "1234", ""}, {"an app", "https://app.example.com/web", ""}, {"an app", "", Incomplete}, {"an app", "a b", UnexpectedWord},
			{"an app", "a --id b", RepeatedOption}, {"an app", "a --output json --query x --change-reference x", ""},
			{"an app", "a --debug --verbose --only-show-errors --acquire-policy-token", ""},
		}},
		google("gcloud projects delete"),
		google("gcloud secrets delete", realValue{"a name", "projects/a/secrets/b", ""}, realValue{"a name", "a --etag x --location y", ""}),
		google("gcloud iam service-accounts delete", realValue{"a name", "ci@my-project.iam.gserviceaccount.com", ""}),
		{"shipped", "gcloud kms keys versions destroy", "gcloud kms keys versions destroy VALUE", single, []realValue{
			{"no key", "1", ""}, {"no key", "", Incomplete}, {"no key", "1 2", UnexpectedWord}, {"no key", "a/1", ValueNotAccepted},
			{"no key", "1 --key web --location eu", ""}, {"a key", "1 --key web --keyring prod --location eu", ""},
			{"no key", "1 --account x --impersonate-service-account x --configuration x --project x", ""},
			{"no key", "1 --billing-project x --verbosity error --format json --flatten x", ""},
			{"no key", "1 --quiet --log-http --user-output-enabled --no-user-output-enabled", ""},
		}},
		{"shipped", "gcloud kms keys versions destroy", "gcloud kms keys versions destroy 1 --key web --keyring prod --location VALUE", quoted, []realValue{
			{"a place", "global", ""}, {"a place", "eu", ""}, {"a place", "''", Incomplete},
		}},
		{"shipped", "gcloud kms keys versions destroy", "gcloud kms keys versions destroy 1 --key web --keyring prod --location VALUE", single, []realValue{
			{"a place", "global", ""}, {"a place", "", Incomplete}, {"a place", "eu 2", UnexpectedWord}, {"a place", "eu --key other", RepeatedOption},
			{"a place", "eu --account x", ""}, {"a place", "eu --quiet --format json", ""},
		}},
		{"shipped", "gcloud storage rm", `gcloud storage rm "gs://photos/VALUE"`, []string{"$X", "${X:-a}"}, []realValue{
			{"an object", "a.jpg", ""}, {"an object", "2026/a.jpg", ""},
		}},
		{"shipped", "gcloud sql instances delete", "gcloud sql instances delete VALUE", quoted, []realValue{
			{"an instance", "orders", ""}, {"an instance", "main:orders", ValueNotAccepted},
		}},
		{"shipped", "gcloud sql instances delete", "gcloud sql instances delete VALUE", single, []realValue{
			{"no option", "orders", ""}, {"no option", "", Incomplete}, {"no option", "orders --async", ""}, {"no option", "a b", UnexpectedWord},
			{"a backup", "orders --enable-final-backup", ""}, {"a backup", "orders --enable-final-backup --final-backup-retention-days 1", ""},
		}},
		{"shipped", "gcloud sql instances delete", "gcloud sql instances delete orders --enable-final-backup --final-backup-retention-days VALUE", quoted, []realValue{
			{"days", "1", ""}, {"days", "30", ""}, {"days", "365", ""}, {"days", "0", ValueNotAccepted}, {"days", "366", ValueNotAccepted},
		}},
		{"shipped", "bq rm", "bq rm -t VALUE", quoted, []realValue{
			{"a table", "shop.orders", ""}, {"a table", "main:shop.orders", ""}, {"a table", "''", ValueNotAccepted},
		}},
		{"shipped", "bq rm", "bq rm -f VALUE", single, []realValue{
			{"a table", "-t shop.orders", ""}, {"a dataset", "-r shop", ""}, {"a dataset", "-d shop", ""}, {"not certain", "shop", ""},
			{"not certain", "-t -r shop", ""}, {"not certain", "", Incomplete}, {"not certain", "a b", UnexpectedWord},
		}},
		{"shipped", "bq rm", `bq rm -r "shop_VALUE"`, []string{"$X", "${X:-a}"}, []realValue{{"a dataset", "eu", ""}, {"a dataset", "1", ""}}},
		azure("az keyvault delete", "az keyvault delete", realValue{"a name", "a --resource-group x --no-wait", ""}),
		azure("az group delete", "az group delete",
			realValue{"a name", "a --yes --no-wait --force-deletion-types Microsoft.Compute/virtualMachines", ""}),
		azure("az keyvault secret delete", "az keyvault secret delete --vault-name prod", realValue{"a name", "a --vault-name b", RepeatedOption}),
		{"shipped", "az keyvault secret delete", "az keyvault secret delete --name VALUE", single, []realValue{
			{"no vault", "a", ""}, {"a vault", "a --vault-name prod", ""}, {"a vault", "", Incomplete},
		}},
		{"shipped", "az keyvault secret delete", "az keyvault secret delete --name db --vault-name VALUE", quoted, []realValue{
			{"a vault", "prod", ""}, {"a vault", "''", Incomplete},
		}},
		{"shipped", "az group delete", "az group delete --name web --force-deletion-types VALUE", quoted, []realValue{
			{"a type", "Microsoft.Compute/virtualMachines", ""}, {"a type", "Microsoft.Compute/virtualMachineScaleSets", ""},
			{"a type", "Microsoft.Databricks/workspaces", ValueNotAccepted}, {"a type", "other", ValueNotAccepted},
		}},
		aws("aws dynamodb delete-table", "--table-name", "orders", realValue{"a name", "arn:aws:dynamodb:eu:1:table/orders", ValueNotAccepted}),
		aws("aws ec2 terminate-instances", "--instance-ids", "i-1",
			realValue{"a name", "i-1 --force --no-force", ""}, realValue{"a name", "i-1 --skip-os-shutdown --no-skip-os-shutdown", ""}),
		aws("aws ec2 delete-volume", "--volume-id", "vol-1"),
		aws("aws ec2 delete-snapshot", "--snapshot-id", "snap-1"),
		{"shipped", "aws ec2 deregister-image", "aws ec2 deregister-image --image-id VALUE", quoted, []realValue{
			{"the image alone", "ami-1", ""}, {"the image alone", "''", Incomplete},
		}},
		{"shipped", "aws ec2 deregister-image", "aws ec2 deregister-image --image-id VALUE", []string{"$X", `"$@"`, "*", "{a,b}"}, []realValue{
			{"the image alone", "ami-1", ""}, {"the image alone", "", Incomplete}, {"the image alone", "ami-1 ami-2", UnexpectedWord},
			{"the image alone", "ami-1 --no-delete-associated-snapshots", ""}, {"the image and its snapshots", "ami-1 --delete-associated-snapshots", ""},
			{"the image and its snapshots", "ami-1 --delete-associated-snapshots --no-delete-associated-snapshots", ""},
			{"the image alone", "ami-1 --region x --output json", ""}, {"the image alone", "ami-1 --profile x --color on --debug --no-cli-pager", ""},
			{"the image alone", "ami-1 --endpoint-url https://x", PlaceOption}, {"the image alone", "ami-1 --image-id b", RepeatedOption},
		}},
		{"shipped", "aws ec2 deregister-image", "aws ec2 deregister-image --delete-associated-snapshots --image-id VALUE", quoted, []realValue{
			{"the image and its snapshots", "ami-1", ""}, {"the image and its snapshots", "''", Incomplete},
		}},
		aws("aws cognito-idp delete-user-pool", "--user-pool-id", "eu-west-1_a"),
		aws("aws logs delete-log-group", "--log-group-name", "/aws/lambda/x"),
		aws("aws organizations close-account", "--account-id", "123456789012"),
		{"shipped", secretRule, secretRule + " --secret-id VALUE", quoted, []realValue{
			{"a secret", "db", ""}, {"a secret", "prod/db", ""}, {"a secret", "arn:aws:secretsmanager:eu:1:secret:db-a", ""}, {"a secret", "''", Incomplete},
		}},
		{"shipped", secretRule, secretRule + " --secret-id db" + window + "VALUE", quoted, []realValue{
			{"a number", "7", ""}, {"a number", "30", ""}, {"a number", "6", ValueNotAccepted}, {"a number", "31", ValueNotAccepted},
		}},
		{"shipped", secretRule, secretRule + " --secret-id db" + window + "VALUE", []string{"$X"}, []realValue{
			{"a window", "7", ""}, {"no window", "7 --force-delete-without-recovery", ""}, {"a window", "", Incomplete},
		}},
		{"shipped", "aws s3 rb", "aws s3 rb s3://my-bucket VALUE", []string{"$X", `"$@"`, "*"}, []realValue{
			{"an option", "", ""}, {"an option", "--force", ""}, {"an option", "s3://b", UnexpectedWord},
		}},
		{"shipped", rdsRule, rdsRule + " --db-instance-identifier VALUE", single, []realValue{
			{"nothing else", "a", ""}, {"no snapshot", "a --skip-final-snapshot", ""}, {"a snapshot", "a --final-db-snapshot-identifier b", ""},
			{"a snapshot", "", Incomplete},
		}},
		{"shipped", rdsRule, rdsRule + " --skip-final-snapshot --db-instance-identifier VALUE", quoted, []realValue{
			{"no backups", "a", ""}, {"no backups", "''", Incomplete},
		}},
		{"shipped", rdsRule, rdsRule + " --skip-final-snapshot --db-instance-identifier VALUE", []string{"$X", `"$@"`, "*", "{a,b}"}, []realValue{
			{"no backups", "a", ""}, {"backups", "a --no-delete-automated-backups", ""}, {"both", "a --final-db-snapshot-identifier b", ""},
		}},
		{"shipped", rdsRule, rdsRule + " --db-instance-identifier a --final-db-snapshot-identifier VALUE", quoted, []realValue{
			{"a snapshot", "b", ""}, {"a snapshot", "''", Incomplete},
		}},
		namespaces("kubectl delete namespace"), namespaces("kubectl delete namespaces"), namespaces("kubectl delete ns"),
		{"shipped", "kubectl delete pvc", `kubectl delete pvc "data-VALUE"`, []string{"$X", "${X:-a}"}, []realValue{
			{"a claim", "0", ""}, {"a claim", "web-1", ""}, {"a claim", "a/b", ValueNotAccepted},
		}},
		{"shipped", "helm uninstall", `helm uninstall "web-VALUE"`, []string{"$X", "${X:-a}"}, []realValue{
			{"a release", "a", ""}, {"a release", "1.b", ""}, {"a release", "a/b", ValueNotAccepted},
		}},
		{"shipped", "helm uninstall", `helm uninstall --keep-history "web-VALUE" -n prod`, []string{"$X", "${X:-a}"}, []realValue{
			{"a release", "a", ""}, {"a release", "1.b", ""},
		}},
		{"shipped", "helm uninstall", "helm uninstall web --keep-history --cascade VALUE", quoted, []realValue{
			{"a way", "background", ""}, {"a way", "foreground", ""}, {"a way", "orphan", ValueNotAccepted},
		}},
		{"shipped", "terraform state rm", `terraform state rm "module.VALUE"`, []string{"$X", "${X:-a}"}, []realValue{
			{"an address", "a", ""}, {"an address", `'a["b/c"].d'`, ""},
		}},
		{"shipped", "terraform state rm", "terraform state rm module.a -lock=VALUE", quoted, []realValue{
			{"a lock", "true", ""}, {"a lock", "false", ValueNotAccepted},
		}},
		{"shipped", kmsRule, kmsRule + " --key-id VALUE", quoted, oneKey},
		{"shipped", kmsRule, kmsRule + " --key-id VALUE" + wait + "7", quoted, oneKey},
		{"shipped", kmsRule, kmsRule + " --key-id 1234" + wait + "VALUE", []string{"$X", "${X}", `"$X"`}, []realValue{
			{"a number", "7", ""}, {"a number", "8", ""}, {"a number", "29", ""}, {"a number", "30", ""},
			{"a number", "5", ValueNotAccepted}, {"a number", "31", ValueNotAccepted}, {"a number", "x", ValueNotAccepted},
			{"a number", "", Incomplete}, {"a number", "7 8", UnexpectedWord},
			{"a number", "7 --region x", ""}, {"a number", "7 --profile x", ""}, {"a number", "7 --output json", ""},
			{"a number", "7 --color on", ""}, {"a number", "7 --debug", ""}, {"a number", "7 --no-cli-pager", ""},
			{"a number", "7 --endpoint-url https://x", PlaceOption}, {"a number", "7 --key-id 5", RepeatedOption},
			{"a number", "7" + wait + "7", RepeatedOption},
		}},
		{"shipped", kmsRule, kmsRule + " --key-id mrk-1" + wait + "VALUE", []string{"$X", `"$X"`}, []realValue{
			{"a number", "7", ""}, {"a number", "30", ""}, {"a number", "31", ValueNotAccepted},
		}},
		{"shipped", "aws s3 rm", "aws s3 rm s3://b/VALUE", quoted, []realValue{
			{"a key", "a", ""}, {"a key", "a/b/c", ""}, {"a key", "-a", ""}, {"a key", "file:///x", ""}, {"a key", "", ValueNotAccepted},
		}},
		{"shipped", "aws sqs purge-queue", "aws sqs purge-queue --queue-url VALUE", single, []realValue{
			{"a queue", "https://sqs.example/orders", ""}, {"a queue", "orders", ValueNotAccepted},
			{"a queue", "", Incomplete}, {"a queue", "https://a https://b", UnexpectedWord},
			{"a queue", "https://a --region x", ""}, {"a queue", "https://a --profile x", ""}, {"a queue", "https://a --output json", ""},
			{"a queue", "https://a --color on", ""}, {"a queue", "https://a --debug", ""}, {"a queue", "https://a --no-cli-pager", ""},
			{"a queue", "https://a --endpoint-url https://x", PlaceOption}, {"a queue", "https://a --queue-url https://b", RepeatedOption},
		}},
		{"shipped", "docker volume rm", "docker volume rm VALUE", single, []realValue{
			{"volumes", "a", ""}, {"volumes", "a b", ""}, {"volumes", "", Incomplete}, {"volumes", "--force a", ""}, {"volumes", "-f a", ""},
			{"volumes", "-- a", ""}, {"volumes", "a/b", ValueNotAccepted},
		}},
		{"shipped", "docker volume rm", "docker volume rm pgdata VALUE", single, []realValue{
			{"volumes", "a", ""}, {"volumes", "a b", ""}, {"volumes", "", ""}, {"volumes", "--force", ""},
		}},
		{"shipped", "gh repo archive", "gh repo archive VALUE", []string{"$X", `"$@"`, "*", "{a,b}"}, []realValue{
			{"a name", "octo/demo", ""}, {"a name", "demo", ""}, {"no name", "", ""}, {"no name", "--yes", ""}, {"a name", "demo --yes", ""},
			{"a name", "a b", UnexpectedWord},
		}},
		{"shipped", "gh repo archive", "gh repo archive VALUE", quoted, []realValue{
			{"a name", "octo/demo", ""}, {"a name", "demo", ""}, {"a name", "https://x/octo/demo", ""}, {"a name", "''", ValueNotAccepted},
		}},
		{"shipped", "gh repo delete", "gh repo delete VALUE", []string{"$X", `"$@"`, "*", "{a,b}"}, []realValue{
			{"a name", "octo/demo", ""}, {"a name", "github.com/octo/demo", ""}, {"no name", "", ""}, {"no name", "--yes", ""},
			{"a name", "demo --accept-cascading-deletion-of-private-forks", ""}, {"a name", "a b", UnexpectedWord},
		}},
		{"shipped", "gh repo delete", "gh repo delete VALUE", quoted, []realValue{
			{"a name", "octo/demo", ""}, {"a name", "https://x/octo/demo", ValueNotAccepted}, {"a name", "''", ValueNotAccepted},
		}},
		{"shipped", "git reset", `git reset --hard "origin/VALUE"`, []string{"$X", "${X:-main}"}, []realValue{{"a commit", "main", ""}, {"a commit", "a/b", ""}}},
		{"shipped", "git branch", `git branch -D "fix/VALUE"`, []string{"$X", "${X:-a}"}, []realValue{{"a branch", "a", ""}, {"a branch", "a/b", ""}}},
		{"shipped", "git branch", "git branch -D -- VALUE", single, []realValue{{"a branch", "a", ""}, {"a branch", "a b", ""}, {"a branch", "", Incomplete}}},
		{"shipped", "git push", `git push --force origin "fix/VALUE"`, []string{"$X", "${X:-a}"}, []realValue{{"a branch", "a", ""}, {"a branch", "a/b", ""}}},
		{"shipped", "git push", "git push -f origin VALUE", single, []realValue{
			{"a branch", "main", ""}, {"no branch", "", ""}, {"a branch", "-u main", ""}, {"a branch", "a b", UnexpectedWord}, {"a branch", "-f", RepeatedOption},
			{"a branch", "--force-with-lease main", ""}, {"a branch", "--set-upstream --atomic --no-verify main", ""},
			{"a branch", "--verbose --quiet --progress --porcelain --thin --no-thin main", ""}, {"a branch", "--ipv4 --ipv6 --force-if-includes main", ""},
		}},
		{"shipped", "git push", `git push --force-with-lease "https://host/VALUE"`, []string{"$X", "${X:-a}"}, []realValue{{"a remote", "a.git", ""}}},
		{"shipped", "git stash drop", "git stash drop VALUE", single, []realValue{
			{"an entry", "1", ""}, {"an entry", "", ""}, {"an entry", "--quiet", ""}, {"an entry", "1 2", UnexpectedWord},
		}},
		{"shipped", "docker compose down", "docker compose down --volumes VALUE", single, []realValue{
			{"services", "web", ""}, {"services", "web db", ""}, {"services", "", ""}, {"services", "--volumes", RepeatedOption},
			{"services", "--remove-orphans", ""}, {"services", "--rmi local", ""}, {"services", "--timeout 5 web", ""},
		}},
		{"shipped", "docker compose down", "docker compose down -v --rmi VALUE", quoted, []realValue{
			{"images", "all", ""}, {"images", "local", ""}, {"images", "none", ValueNotAccepted},
		}},
		{"shipped", "rm", "rm VALUE", single, []realValue{
			{"paths", "a", ""}, {"paths", "a b", ""}, {"paths", "", Incomplete}, {"paths", "-rf a", ""}, {"paths", "-- -a", ""},
			{"paths", "--recursive --dir --force a", ""}, {"paths", "-i -I --interactive --verbose a", ""},
			{"paths", "--one-file-system --preserve-root --no-preserve-root a", ""}, {"paths", "-x a", ""},
		}},

		{"demo.First", "demo delete", "demo delete a/b --mode VALUE", quoted, []realValue{
			{"slow", "slow", ""}, {"fast", "fast", ""}, {"no mode that is known", "other", ""},
		}},
		{"demo.First", "demo delete", "demo delete -- VALUE", quoted, []realValue{
			{"any thing", "a/b", ""}, {"setup", "setup/b", ""}, {"support", "support/b", ""}, {"job", "job/b", ""}, {"part", "part/b", ""},
			{"unsure", "unsure/b", ""}, {"gap", "gap/b", ""},
		}},
		{"demo.Second", "demo delete", "demo delete VALUE", single, append([]realValue{
			{"never", "", Incomplete}, {"never", "never/a never/b", ""}, {"week", "--force week/a", ""}, {"week", "week/a --place x", ""},
		}, kinds...)},
		{"demo.Second", "demo delete", "demo delete week/VALUE", quoted, []realValue{
			{"week", "a", ""}, {"week", "a/b", ValueNotAccepted}, {"never in the name", "never", ""},
		}},
		{"demo.Second", "demo delete", "demo delete week/a --place VALUE", quoted, []realValue{{"a place", "x", ""}, {"a place", "''", Incomplete}}},
		{"demo.Second", "demo delete", "demo delete week/a --place VALUE", []string{"$X", `"$@"`, "*", "{a,b}"}, []realValue{
			{"a place", "x", ""}, {"a place", "x --force", ""}, {"a place", "", Incomplete}, {"a place", "x --place y", RepeatedOption},
			{"another thing", "x never/a", ""}, {"another thing", "x fine/a", ""},
		}},
		{"demo.Second", "demo wipe", "demo wipe -- VALUE", quoted, []realValue{{"named", "a", ""}, {"named", "-a", ""}, {"named", "''", ValueNotAccepted}}},
		{"demo.Second", "demo wipe", "demo wipe -- VALUE", []string{"$X", "*"}, []realValue{{"named", "a", ""}, {"not named", "", ""}}},
		// A sign that is not covered may be in a variable too. The test of the signs has it.
		{"demo.Second", "demo clear", `demo clear north "la-VALUE" --place west`, []string{"$X", "${X:-a}"}, []realValue{
			{"named", "mp", ""}, {"named", "a.b", ""}, {"named", "a/b", ValueNotAccepted},
		}},
		{"demo.Second", "demo clear", `demo clear "no-VALUE"`, []string{"$X", "${X:-a}"}, []realValue{
			{"a shelf", "rth", ""}, {"a shelf", "a/b:c", ""}, {"a shelf", "x;y", ""},
		}},
		{"demo.Second", "demo drop", "demo drop -- VALUE", quoted, []realValue{{"a name", "a", ""}, {"a name", "--purge", ""}}},
		{"demo.Second", "demo close", "demo close a --mode VALUE", quoted, modes("soft", "slow", "hard")},
		{"demo.Second", "demo close", "demo close a --mode VALUE", []string{"$X"}, append(modes("soft", "slow", "hard"), realValue{"soft", "", Incomplete})},
		{"demo.Second", "demo seal", "demo seal a --mode VALUE", quoted, modes("soft", "slow")},
		{"demo.Second", "demo keep", "demo keep a --mode VALUE", quoted, modes("usual", "timed")},
		{"demo.Second", "demo expire", "demo expire --name a --days VALUE", []string{"$X", `"$X"`}, []realValue{
			{"a number", "7", ""}, {"a number", "30", ""}, {"a number", "6", ValueNotAccepted}, {"a number", "7 --name b", RepeatedOption},
		}},
		{"demo.OneWord", "erase", "erase VALUE", single, []realValue{
			{"paths", "a", ""}, {"paths", "a b", ""}, {"paths", "", Incomplete}, {"paths", "-rf a", ""}, {"paths", "--recursive a", ""},
			{"paths", "--force a", ""}, {"paths", "--shelf north a", ""}, {"paths", "-- -a", ""}, {"paths", "''", ValueNotAccepted},
		}},
	}
}

// contradicts says why the answer for an open word is not true for all of the
// real ones, or nothing when it is.
func contradicts(open ThingResult, real []ThingResult) string {
	if open.Verdict == DontKnow {
		return ""
	}
	best := func(verdicts ...Verdict) bool {
		return !slices.ContainsFunc(real, func(r ThingResult) bool { return !slices.Contains(verdicts, r.Verdict) })
	}
	fits := map[Verdict]bool{No: best(No), If: best(If, Until, Yes), Until: best(Until, Yes), Yes: best(Yes)}
	if !fits[open.Verdict] {
		return "another answer"
	}
	if open.Verdict == No {
		sameForm := !slices.ContainsFunc(real, func(r ThingResult) bool { return r.Reason != open.Reason })
		if open.Reason != TimeOver && !sameForm {
			return "another form of no"
		}
		return ""
	}
	longer, hasEndless, hasLimit, eachAtLeast := false, false, false, true
	periods := map[time.Duration]bool{}
	for _, r := range real {
		switch {
		case !sameSteps(open.UndoSteps, r.UndoSteps):
			return "another undo"
		case r.Verdict == If && (r.Reason != open.Reason || r.Condition != open.Condition):
			return "another condition"
		case r.Verdict == If && r.Limit == nil && open.Limit != nil:
			return "a limit, but one condition has none"
		case r.Limit == nil:
			hasEndless = true
			continue
		}
		hasLimit = true
		periods[r.Limit.Period] = true
		eachAtLeast = eachAtLeast && r.Limit.AtLeast
		longer = longer || open.Limit != nil && open.Limit.Period > r.Limit.Period
	}
	switch {
	case open.Limit == nil && hasLimit:
		return "no limit, but one has a limit"
	case open.Limit == nil:
		return ""
	case longer:
		return "a longer limit"
	case !open.Limit.AtLeast && (len(periods) > 1 || hasEndless || eachAtLeast):
		return "at least is missing"
	}
	return ""
}

// sameSteps compares the steps apart from the names. A placeholder stands for any
// word, and several things have the same steps several times.
func sameSteps(open, real []Shown) bool {
	contains := func(all []Shown, step Shown) bool {
		return slices.ContainsFunc(all, func(other Shown) bool { return fitsStep(other, step) })
	}
	return !slices.ContainsFunc(open, func(s Shown) bool { return !contains(real, s) }) &&
		!slices.ContainsFunc(real, func(s Shown) bool { return !contains(open, s) })
}

func fitsStep(a, b Shown) bool {
	first, second := strings.Fields(a.Command), strings.Fields(b.Command)
	if a.Text != b.Text {
		return false
	}
	// The options for the place come from the real value itself.
	for _, option := range []string{
		" --region ", " --profile ", " --place ",
		" --account ", " --impersonate-service-account ", " --configuration ", " --project ", " --subscription ",
	} {
		if strings.Contains(a.Command, option) != strings.Contains(b.Command, option) {
			before, _, _ := strings.Cut(a.Command, option)
			other, _, _ := strings.Cut(b.Command, option)
			first, second = strings.Fields(before), strings.Fields(other)
		}
	}
	return slices.EqualFunc(first, second, func(x, y string) bool {
		return x == y || strings.Contains(x, "<") || strings.Contains(y, "<")
	})
}

// realAnswers asks for each real value at one moment. It gives a problem when a
// value that is stopped is not marked, or the other way round.
func (c openCall) realAnswers(ask func(string, *time.Time) Answer, ran *time.Time) (all []realAnswer, problems []string) {
	left := map[string]bool{}
	for _, value := range c.values {
		command := strings.ReplaceAll(c.call, "VALUE", value.text)
		results := ask(command, ran).Results
		reason := results[0].Reason
		isAboutTheCase := results[0].Verdict != DontKnow || slices.Contains([]Reason{CaseNotCovered, MayBeOver}, reason)
		left[value.ofCase] = left[value.ofCase] || value.stoppedBy == ""
		switch {
		case value.stoppedBy == "" && !isAboutTheCase:
			problems = append(problems, fmt.Sprintf("%q is stopped by %q", command, reason))
		case value.stoppedBy != "" && !slices.Contains(canBeStopped, value.stoppedBy):
			problems = append(problems, fmt.Sprintf("%q may not be left out for %q", command, value.stoppedBy))
		case value.stoppedBy != "" && reason != value.stoppedBy:
			problems = append(problems, fmt.Sprintf("%q gives %q and not %q", command, reason, value.stoppedBy))
		case value.stoppedBy == "":
			all = append(all, realAnswer{command, results[0]}) // the answer for the whole command
		}
	}
	for name, hasValue := range left {
		if !hasValue {
			problems = append(problems, fmt.Sprintf("%q: no value is left for the case %q", c.call, name))
		}
	}
	return all, problems
}

func TestTheAnswerForAnOpenWordIsTrueForEveryValue(t *testing.T) {
	catalogues := map[string]called{}
	for _, c := range everyCatalogue() {
		catalogues[c.name] = c
	}
	for _, c := range openCalls() {
		ask := catalogues[c.catalogue].ask
		periods := []time.Duration{day}
		real, _ := c.realAnswers(ask, nil)
		for _, r := range real {
			if limit := r.result.Limit; limit != nil && !slices.Contains(periods, limit.Period) {
				periods = append(periods, limit.Period)
			}
		}
		for _, open := range c.open {
			command := strings.ReplaceAll(c.call, "VALUE", open)
			for _, ran := range momentsFor(periods...) {
				real, problems := c.realAnswers(ask, ran)
				for _, problem := range problems {
					t.Error(problem)
				}
				// The first result is the answer for the command.
				answer := ask(command, ran).Results[0]
				if message := promisesTooMuch(c.rule, command, ran, answer, real); message != "" {
					t.Error(message)
				}
			}
		}
	}
}

// A rule with several cases needs a list of real values, and one that can go on
// after a word that adds words needs every option in it.
func TestEveryRuleWithSeveralCasesHasRealValues(t *testing.T) {
	for _, c := range everyCatalogue() {
		for _, rule := range c.rules.All() {
			var values []string
			for _, call := range openCalls() {
				if call.catalogue == c.name && call.rule == rule.CommandName {
					for _, value := range call.values {
						values = append(values, strings.Fields(value.text)...)
					}
				}
			}
			if rule.MostCases() > 1 && len(values) == 0 {
				t.Errorf("%s: %s has several cases and no real values", c.name, rule.CommandName)
			}
			if rule.WorseOption != rules.None || rule.Things.TakenFrom == rules.Nowhere {
				continue
			}
			for _, option := range rule.Options {
				// One that stands only before the subcommand cannot be added behind it.
				if option.StandsAfter() && !slices.Contains(values, option.Name) {
					t.Errorf("%s: %s has no real value with %s", c.name, rule.CommandName, option.Name)
				}
			}
		}
	}
}

func TestWhatContradictsARealValue(t *testing.T) {
	const week, month = 7 * day, 30 * day
	steps := func(command string) []Shown { return []Shown{{Command: command}} }
	restore, other := steps("demo restore <thing>"), steps("demo rebuild <thing>")
	yes := ThingResult{Verdict: Yes, Reason: NoFixedEnd, UndoSteps: restore}
	until := func(period time.Duration, atLeast bool) ThingResult {
		return ThingResult{Verdict: Until, Reason: TimeLimit, UndoSteps: restore, Limit: &Limit{Period: period, AtLeast: atLeast}}
	}
	onlyIf := func(condition string, l *Limit) ThingResult {
		return ThingResult{Verdict: If, Reason: DependsOnSetup, Condition: condition, UndoSteps: restore, Limit: l}
	}
	no := func(reason Reason) ThingResult { return ThingResult{Verdict: No, Reason: reason} }
	notKnown, mayBeOver := ThingResult{Reason: CaseNotCovered}, ThingResult{Reason: MayBeOver}
	rebuild := yes
	rebuild.UndoSteps = other

	for _, wrong := range []struct {
		name string
		open ThingResult
		real []ThingResult
	}{
		{"a no, and one is not", no(Documented), []ThingResult{no(Documented), yes}},
		{"two forms of no", no(Documented), []ThingResult{no(Documented), no(NotMentioned)}},
		{"the time is over, but not for one", no(TimeOver), []ThingResult{no(TimeOver), until(month, false)}},
		{"the time is over, and may be over for one", no(TimeOver), []ThingResult{no(TimeOver), mayBeOver}},
		{"an if, and one is a no", onlyIf("on", nil), []ThingResult{onlyIf("on", nil), no(Documented)}},
		{"an if with two conditions", onlyIf("on", nil), []ThingResult{onlyIf("on", nil), onlyIf("saved", nil)}},
		{"an if with another undo", onlyIf("on", nil), []ThingResult{onlyIf("on", nil), rebuild}},
		{"an if without a limit, and one has one", onlyIf("on", nil), []ThingResult{onlyIf("on", nil), onlyIf("on", &Limit{Period: week})}},
		{"an if with a limit, and one has none", onlyIf("on", &Limit{Period: week, AtLeast: true}), []ThingResult{onlyIf("on", nil), until(week, false)}},
		{"an until, and one is an if", until(week, false), []ThingResult{until(week, false), onlyIf("on", &Limit{Period: week})}},
		{"an until with another undo", until(week, true), []ThingResult{until(week, false), rebuild}},
		{"a yes, and one has a limit", yes, []ThingResult{yes, until(week, false)}},
		{"a yes with another undo", yes, []ThingResult{yes, rebuild}},
		{"the longer of two limits", until(month, true), []ThingResult{until(week, false), until(month, false)}},
		{"two lengths without at least", until(week, false), []ThingResult{until(week, false), until(month, false)}},
		{"one has no end, without at least", until(week, false), []ThingResult{until(week, false), yes}},
		{"all are at least, without at least", until(week, false), []ThingResult{until(week, true), until(week, true)}},
		{"one is not covered", yes, []ThingResult{yes, notKnown}},
		{"one may be over", until(week, true), []ThingResult{until(week, true), mayBeOver}},
	} {
		if contradicts(wrong.open, wrong.real) == "" {
			t.Errorf("%s: this has to be refused", wrong.name)
		}
	}
	for _, right := range []struct {
		open ThingResult
		real []ThingResult
	}{
		{ThingResult{Reason: VariableDecides}, []ThingResult{yes, no(Documented)}},
		{no(Documented), []ThingResult{no(Documented), no(Documented)}},
		{no(TimeOver), []ThingResult{no(TimeOver), no(Documented)}},
		{onlyIf("on", nil), []ThingResult{onlyIf("on", nil), yes}},
		{onlyIf("on", &Limit{Period: week, AtLeast: true}), []ThingResult{onlyIf("on", &Limit{Period: month}), until(week, false)}},
		{until(week, true), []ThingResult{until(week, false), until(month, false), yes}},
		{until(week, false), []ThingResult{until(week, false), until(week, true)}},
	} {
		if why := contradicts(right.open, right.real); why != "" {
			t.Errorf("%v %+v: refused, because of %s", right.open.Verdict, right.open.Limit, why)
		}
	}
}

// A mistake in the matcher must not take a value out of the comparison unseen.
func TestAMarkedValueHasToBeStoppedForItsReason(t *testing.T) {
	ask := everyCatalogue()[2].ask
	for name, values := range map[string][]realValue{
		"another reason":        {{"soft", "soft", ""}, {"soft", "other", Incomplete}},
		"not stopped at all":    {{"soft", "soft", ""}, {"slow", "slow", ValueNotAccepted}, {"slow", "slow", ""}},
		"stopped, not marked":   {{"soft", "other", ""}},
		"no value left":         {{"soft", "soft", ""}, {"slow", "other", ValueNotAccepted}},
		"not a reason for this": {{"soft", "soft", ""}, {"soft", "soft --foo", UnknownOption}},
	} {
		c := openCall{call: "demo seal a --mode VALUE", values: values}
		if _, problems := c.realAnswers(ask, nil); len(problems) == 0 {
			t.Errorf("%s: this has to be refused", name)
		}
	}
}
