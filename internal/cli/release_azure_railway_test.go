package cli

import (
	"slices"
	"strings"
	"testing"
)

const (
	deleteApp           = "az ad app delete --id 11111111-2222-3333-4444-555555555555"
	deleteRailwayVolume = "railway volume delete --volume data"
)

// otherRailwayNames are the other documented names of railway volume delete.
var otherRailwayNames = []string{
	"railway volume remove", "railway volume rm", "railway volumes delete", "railway volumes remove", "railway volumes rm",
}

func registeredApp() cloudCase {
	return cloudCase{
		command: deleteApp, first: "IF it is the app of an organization and nobody has deleted it permanently, until ",
		lost: []string{
			"lost: the policies of its service principal, such as those for Conditional Access",
			"lost: the app, if it was the app of a personal account or somebody deletes it permanently",
		},
		before: []string{"before: nothing can show this in advance"},
		after: []string{
			`after: is the app in the list, with the same "appId", "id" or "identifierUris" and a "deletedDateTime" less than 30 days ago?` +
				" | az rest --method get --url https://graph.microsoft.com/v1.0/directory/deletedItems/microsoft.graph.application",
		},
		undo: []string{
			`undo: in the Microsoft Entra admin center, open "App registrations", then "Deleted applications", select the app and choose "Restore app registration"`,
		},
		notes: []string{
			"note: do it as soon as you can. One page says up to 30 days, and somebody can delete the app permanently at any time",
			"note: until the undo, the app is suspended and nobody can use it",
			"note: the pages do not agree on whether the service principal comes back with the app. Look for it after the undo. If it is missing, it has to be restored through Microsoft Graph, because the admin center does not show deleted ones",
			"note: settings of the application proxy do not come back through the admin center. They have to be recovered through Microsoft Graph, and that can take up to 24 hours",
			`note: the list can have several pages. If the app is not in the output but "@odata.nextLink" is, the app can be on a later one`,
			"note: the undo needs the owner of the app or an administrator role, such as Application Administrator",
			"note: the secrets come back as they were when the app was deleted. The pages do not name certificates and federated credentials, so try a sign-in after the undo",
			"note: the admin center cannot restore an agent identity blueprint. That needs Microsoft Graph",
		},
	}
}

func TestExpectedAnswersForAnApp(t *testing.T) {
	app := registeredApp()
	for _, command := range []string{
		deleteApp, "az ad app delete --id=https://app.example.com/web", "az ad app delete --id api://web/x",
		deleteApp + " -o json --query x --change-reference x --debug --verbose --only-show-errors --acquire-policy-token",
		`az ad app delete --id "$APP"`, "az ad app delete --id $APP",
	} {
		expected{command, "", 3, app.first + "30 days after you run it", app.rows(false, "")}.check(t)
	}
	expected{app.command, "2h", 3, app.first + "2027-01-25 03:10 +09:00 (29 days 22 hours left)", app.rows(true, "")}.check(t)
	over := []string{app.lost[0], "lost: the app and its service principal"}
	atTheEnd{app.command, "2026-11-26", 3, app.first, app.rows(true, ""), over}.check(t)
}

func railwayVolume() cloudCase {
	return cloudCase{
		command: deleteRailwayVolume, first: "IF you have the email with the restoration link, until ",
		lost:   []string{"lost: the volume and its data, if you do not have the email or its link no longer works"},
		before: []string{"before: nothing can show this in advance"},
		undo:   []string{"undo: open the restoration link in the email from Railway"},
		notes: []string{
			"note: the email goes to the admins of the workspace, so ask them at once",
			"note: expect the data of every environment to go, also when the command names one. Railway's program only looks the volume up there, and then deletes the whole volume by its ID",
			"note: do it at once, because the volume can be deleted for good before the 48 hours are over",
			"note: another page of Railway calls the deletion permanent, so do not count on the undo",
			"note: without the email, look for the volume in the dashboard and ask the support of Railway at once. That is a chance and no promise",
			"note: no page says whether the volume is attached to its service again after the undo, so look at that",
			"note: a backup is no certain way back. Wiping a volume deletes its backups, and the pages do not say that deleting it keeps them",
		},
	}
}

func TestExpectedAnswersForARailwayVolume(t *testing.T) {
	volume := railwayVolume()
	ran := volume
	ran.after = []string{"after: nothing can show this any more"}
	over := []string{"lost: the volume and its data"}
	for _, name := range append([]string{"railway volume delete"}, otherRailwayNames...) {
		for _, options := range []string{
			" --volume data", " -v data", " --volume=data --yes --json", " -y -p shop -e production -s db -v data",
			" --project shop --environment=production --service db --volume data", ` --volume "$VOLUME"`, " --volume $VOLUME",
		} {
			expected{name + options, "", 3, volume.first + "2 days after you run it", volume.rows(false, "")}.check(t)
		}
		expected{name + " --volume data", "2h", 3, volume.first + "2026-12-28 03:10 +09:00 (1 day 22 hours left)", ran.rows(true, "")}.check(t)
		atTheEnd{name + " --volume data", "2026-12-24", 3, volume.first, ran.rows(true, ""), over}.check(t)
	}
}

func TestAzureAndRailwayCommandsWithoutAnAnswer(t *testing.T) {
	notInRule := func(option, command string) string {
		return "the option " + option + ` is not in the rule for "` + command + `"`
	}
	for command, first := range map[string]string{
		"az ad app delete":                              "the command needs --id",
		"az ad app delete --id ''":                      "--id has no value",
		"az ad app delete web":                          `"web" is not expected after "az ad app delete"`,
		deleteApp + " other":                            `"other" is not expected after "az ad app delete --id 11111111-2222-3333..."`,
		deleteApp + " --id other":                       "--id is given twice",
		"az ad app delete --name web":                   notInRule("--name", "az ad app delete"),
		deleteApp + " --subscription main":              notInRule("--subscription", "az ad app delete"),
		deleteApp + " --help":                           notInRule("--help", "az ad app delete"),
		"sudo " + deleteApp:                             "sudo may make az act on another account",
		"az ad sp delete --id 1":                        `no rule for "az ad sp delete"`,
		"az ad app credential delete --id 1 --key-id 2": `no rule for "az ad app credential"`,
		"az ad app owner remove --id 1":                 `no rule for "az ad app owner"`,
		"railway volume delete":                         "the command needs --volume",
		"railway volumes rm --yes":                      "the command needs --volume",
		"railway volume delete data":                    `"data" is not expected after "railway volume delete"`,
		deleteRailwayVolume + " -v other":               "-v is given twice",
		deleteRailwayVolume + " --help":                 notInRule("--help", "railway volume delete"),
		"railway volumes rm -v data -yv x":              notInRule("-yv", "railway volumes rm"),
		"railway volume detach --volume data":           `no rule for "railway volume detach"`,
		"railway volume del --volume data":              `no rule for "railway volume del"`,
		"railway delete --project shop":                 `no rule for "railway delete"`,
		"railway --project shop volume delete -v data":  `the option --project is not in any rule for "railway"`,
		"sudo railway volume delete --volume data":      "sudo may make railway act on another account",
		`railway volume delete --volume data "$X"`:      `"$X" is not expected after "railway volume delete --volume data"`,
	} {
		noAnswer(t, command, first)
	}
}

// Every one of the names answers, and nothing else after "railway volume" does.
func TestTheListHasEveryRailwayName(t *testing.T) {
	var listed []string
	for name := range strings.Lines(call("--list").run(t).stdout) {
		if strings.HasPrefix(name, "railway ") {
			listed = append(listed, strings.TrimSuffix(name, "\n"))
		}
	}
	if want := slices.Sorted(slices.Values(append([]string{"railway volume delete"}, otherRailwayNames...))); !slices.Equal(listed, want) {
		t.Errorf("got %q, want %q", listed, want)
	}
}
