package cli

import (
	"io"
	"strings"

	"github.com/kanywst/takebacks/internal/engine"
)

const maxCommandBytes = 65536

// request is what one call asks for: a fixed text, the list of the commands or a
// question.
type request struct {
	onlyText string // the text for --help or --version
	onlyList bool
	question engine.Question
	asJSON   bool
}

// readCall reads the arguments and, when it is needed, standard input. An error
// means that standard input could not be read.
func readCall(inv Invocation) (request, *usageProblem, error) {
	if len(inv.Arguments) == 1 {
		switch inv.Arguments[0] {
		case "--help", "-h":
			return request{onlyText: helpText}, nil, nil
		case "--version":
			return request{onlyText: versionText()}, nil, nil
		case "--list":
			return request{onlyList: true}, nil, nil
		}
	}
	sorted, wrong := sortArguments(inv.Arguments)
	if wrong != nil {
		return request{}, wrong, nil
	}
	text, wrong, err := commandText(inv, sorted.command)
	if wrong != nil || err != nil {
		return request{}, wrong, err
	}
	ranAt, wrong := readRan(sorted.ran, inv.Now, inv.Zone)
	question := engine.Question{CommandText: text, RanAt: ranAt, Now: inv.Now, Zone: inv.Zone}
	return request{question: question, asJSON: sorted.asJSON}, wrong, nil
}

// given is what the arguments hold. The texts are nil when they are not there.
type given struct {
	command, ran *string
	asJSON       bool
}

// sortArguments finds the command and our own options. Of several problems it
// gives the first one in a fixed order.
func sortArguments(arguments []string) (given, *usageProblem) {
	var sorted given
	var words []string // the unknown options too, because they belong to a command without quotes
	var unknown string
	quoted, others := false, 0 // of the words that are no option
	var ofOption *usageProblem
	wrong := func(problem, help string) {
		if ofOption == nil {
			ofOption = &usageProblem{problem: problem, help: help}
		}
	}
	for i := 0; i < len(arguments); i++ {
		argument := arguments[i]
		name, value, attached := strings.Cut(argument, "=")
		switch {
		case argument == "--help" || argument == "-h" || argument == "--version" || argument == "--list":
			return given{}, &usageProblem{problem: argument + " works only by itself", help: seeHelp}
		case name == "--json":
			switch {
			case sorted.asJSON:
				wrong("--json is given twice", seeHelp)
			case attached:
				wrong("--json takes no value", seeHelp)
			}
			sorted.asJSON = true
		case name == "--ran":
			if !attached && i+1 < len(arguments) && !strings.HasPrefix(arguments[i+1], "-") {
				i++
				value = arguments[i]
			}
			switch {
			case sorted.ran != nil:
				wrong("--ran is given twice", seeHelp)
			case value == "":
				wrong("--ran needs a value", ranForms)
			}
			sorted.ran = &value
		default:
			if len(argument) > 1 && argument[0] == '-' && unknown == "" {
				unknown = argument
			}
			spaced := strings.Contains(argument, " ")
			ofUnknown := i > 0 && unknown != "" && arguments[i-1] == unknown && !spaced // its value, as in --rn 2h
			if !strings.HasPrefix(argument, "-") && !ofUnknown {
				others++
				quoted = quoted || spaced
			}
			words = append(words, argument)
		}
	}
	switch {
	case unknown != "" && quoted && others == 1 && ofOption != nil:
		return given{}, ofOption // the command has its quotes, so the options are meant for us
	case unknown != "" && (len(words) == 1 || quoted && others == 1):
		return given{}, &usageProblem{problem: "unknown option " + shortened(unknown), help: seeHelp}
	case unknown != "":
		return given{}, severalArguments(len(words))
	case ofOption != nil:
		return given{}, ofOption
	case len(words) > 1:
		return given{}, severalArguments(len(words))
	case len(words) == 1:
		sorted.command = &words[0]
	}
	return sorted, nil
}

// commandText gives the command, from standard input when there is no argument.
func commandText(inv Invocation, argument *string) (string, *usageProblem, error) {
	text := ""
	switch {
	case argument != nil:
		text = *argument
	case !inv.InputIsTerminal:
		// One byte more than allowed shows that it is too long.
		read, err := io.ReadAll(io.LimitReader(inv.StandardInput, maxCommandBytes+1))
		if err != nil {
			return "", nil, err
		}
		text = string(read)
	}
	switch {
	case strings.Trim(text, " \t\r\n") == "":
		return "", &usageProblem{problem: "no command given", help: usageText}, nil
	case len(text) > maxCommandBytes:
		return "", &usageProblem{problem: "the command is longer than 64 KiB", help: "give one command at a time\n"}, nil
	}
	return text, nil, nil
}
