package cli

import (
	"slices"
	"strings"
	"testing"

	"github.com/kanywst/takebacks/internal/demo"
	"github.com/kanywst/takebacks/internal/rules"
)

// takesSecrets has the options that take a token or a password, each with a call
// that is good without it.
var takesSecrets = []struct{ call, option string }{
	{"npm unpublish octo-demo", "--otp"},
	{"kubectl delete pvc data", "--token"},
	{"kubectl delete pvc data", "--username"},
	{"kubectl delete pvc data", "--password"},
	{"kubectl delete ns web", "--token"},
	{"kubectl delete ns web", "--username"},
	{"kubectl delete ns web", "--password"},
	{"helm uninstall web", "--kube-token"},
	{"helm uninstall web --keep-history", "--kube-token"},
	{"gcloud projects delete my-project", "--trace-token"},
	{"gcloud projects delete my-project", "--access-token-file"},
	{"gcloud secrets delete db", "--trace-token"},
	{"gcloud secrets delete db", "--access-token-file"},
	{deleteAccount, "--trace-token"},
	{deleteAccount, "--access-token-file"},
	{"gcloud storage rm gs://photos/a.jpg", "--trace-token"},
	{"gcloud storage rm gs://photos/a.jpg", "--access-token-file"},
	{destroyVersion + ofTheKey, "--trace-token"},
	{destroyVersion + ofTheKey, "--access-token-file"},
	{deleteInstance, "--trace-token"},
	{deleteInstance, "--access-token-file"},
	{deleteRailwayVolume, "--2fa-code"},
	{"railway volume remove -v data", "--2fa-code"},
	{"railway volume rm -v data", "--2fa-code"},
	{"railway volumes delete -v data", "--2fa-code"},
	{"railway volumes remove -v data", "--2fa-code"},
	{"railway volumes rm -v data", "--2fa-code"},
}

const secret = "s3cret-value"

// withSecret gives the call with the secret, in both forms, directly after the
// tool and at the end.
func withSecret(call, option string) []string {
	tool, rest, _ := strings.Cut(call, " ")
	var calls []string
	for _, given := range []string{option + "=" + secret, option + " " + secret} {
		calls = append(calls, tool+" "+given+" "+rest, call+" "+given)
	}
	return calls
}

// secretProblem says what is wrong with the answer for a command with a secret.
func secretProblem(t *testing.T, command string, parts steps) string {
	t.Helper()
	asText := call(command).runWith(t, parts)
	asJSON := call(command, "--json").runWith(t, parts)
	for _, output := range []string{asText.stdout, asText.stderr, asJSON.stdout, asJSON.stderr} {
		if strings.Contains(output, secret) {
			return "the secret is repeated"
		}
	}
	if asText.code != 5 || !strings.Contains(asJSON.stdout, `"reason": "unknown-option"`) {
		return "it gets an answer: " + firstLine(asText.stdout)
	}
	return ""
}

func TestAnOptionForASecretGetsNoAnswer(t *testing.T) {
	for _, test := range takesSecrets {
		if r := call(test.call).run(t); r.code == 5 {
			t.Errorf("%s: without the secret it needs an answer, got %q", test.call, firstLine(r.stdout))
		}
		for _, command := range withSecret(test.call, test.option) {
			if problem := secretProblem(t, command, shippedSteps()); problem != "" {
				t.Errorf("%s: %s", command, problem)
			}
		}
	}

	// A rule that knows such an option is refused, and so is a value in the output.
	knows := demo.OneWord().All()[0]
	knows.Options = append(slices.Clone(knows.Options), rules.Option{
		Name: "--token", Spellings: []string{"--token"}, Position: rules.AfterCommand,
		TakesValue: rules.Yes, Effect: rules.Nothing, SelectsPlace: rules.No,
	})
	parts := shippedSteps()
	parts.rules = func() rules.Catalogue { return rules.New(knows) }
	for _, command := range withSecret("erase a", "--token") {
		if problem := secretProblem(t, command, parts); !strings.HasPrefix(problem, "it gets an answer") {
			t.Errorf("%s: got %q", command, problem)
		}
	}
	if problem := secretProblem(t, "erase --"+secret, parts); problem != "the secret is repeated" {
		t.Errorf("a secret that is repeated: got %q", problem)
	}
}

// Terraform has no option of its own for a secret, but a variable can hold one.
// The option is harmless, so there is an answer, and it does not repeat the value.
func TestASecretInAVariableOfTerraformIsNotRepeated(t *testing.T) {
	for command, code := range map[string]int{
		"terraform destroy -var=password=" + secret:                     4,
		"terraform destroy -var password=" + secret:                     4,
		"terraform state rm -var=password=" + secret + " module.a":      3,
		"terraform state rm -var 'password=" + secret + "' module.a":    3,
		"terraform destroy -var=password=" + secret + " -out=somewhere": 5,
	} {
		for _, r := range []result{call(command).run(t), call(command, "--json").run(t)} {
			if r.code != code || strings.Contains(r.stdout+r.stderr, secret) {
				t.Errorf("%s: got %d %q", command, r.code, r.stdout+r.stderr)
			}
		}
	}
}

// showsInput says whether the answer of a rule can have a command with a name or
// a value from the input.
func showsInput(r rules.Rule) bool {
	var shown []*rules.CommandTemplate
	for _, outcome := range r.Outcomes {
		for _, step := range outcome.UndoSteps {
			shown = append(shown, step.Command)
		}
		for _, check := range outcome.Checks {
			shown = append(shown, check.Command)
		}
		for _, note := range outcome.Notes {
			shown = append(shown, note.Command)
		}
	}
	carriesOver := slices.ContainsFunc(r.Options, func(o rules.Option) bool { return o.CarriedOver == rules.Yes })
	return slices.ContainsFunc(shown, func(command *rules.CommandTemplate) bool {
		return command != nil && (carriesOver || slices.ContainsFunc(command.Placeholders, func(p rules.Placeholder) bool {
			return p.FilledFrom != rules.Person
		}))
	})
}

func withoutCall(all []rules.Rule, calls []string) []string {
	var missing []string
	for _, rule := range all {
		if !slices.ContainsFunc(calls, func(call string) bool { return isCallOf(call, rule.CommandName) }) {
			missing = append(missing, rule.CommandName)
		}
	}
	return missing
}

// isCallOf allows options between the tool and the rest of the name.
func isCallOf(call, name string) bool {
	tool, rest, _ := strings.Cut(name, " ")
	call = strings.TrimPrefix(call, "sudo ") + " "
	return strings.HasPrefix(call, tool+" ") && strings.Contains(call, " "+rest+" ") || rest == "" && strings.HasPrefix(call, tool+" ")
}

func TestTheListsOfCommandsHaveEveryRule(t *testing.T) {
	shipped := rules.Shipped().All()
	for _, rule := range slices.Concat(shipped, demo.First().All(), demo.Second().All()) {
		if !slices.Contains(shownTools, rule.VendorTool) {
			t.Errorf("%s is not in the list of tools", rule.VendorTool)
		}
	}
	if missing := withoutCall(shipped, shippedCommands); len(missing) > 0 {
		t.Errorf("no command for %q", missing)
	}
	var open []string
	for _, command := range openCommands {
		open = append(open, command.command)
	}
	needsOpen := slices.DeleteFunc(slices.Clone(shipped), func(r rules.Rule) bool { return !showsInput(r) })
	if missing := withoutCall(needsOpen, open); len(missing) > 0 {
		t.Errorf("no command with open places for %q", missing)
	}
	// A rule that nobody thought of is noticed.
	erase := demo.OneWord().All()
	if len(withoutCall(erase, shippedCommands)) != 1 || showsInput(erase[0]) || !showsInput(demo.First().All()[0]) {
		t.Error("a rule without a command in the lists has to be noticed")
	}
	for call, want := range map[string]bool{
		"aws s3 rm x": true, "aws --profile p s3 rm x": true, "sudo aws s3 rm": true, "aws s3 rmx": false, "gh s3 rm": false,
	} {
		if isCallOf(call, "aws s3 rm") != want {
			t.Errorf("%s: got %v", call, !want)
		}
	}
}
