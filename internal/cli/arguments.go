package cli

import (
	"io"
	"strings"

	"github.com/kanywst/takebacks/internal/engine"
)

const maxCommandBytes = 65536

// request is what one call asks for: a fixed text or a question.
type request struct {
	onlyText string // the text for --help or --version
	question engine.Question
}

// readCall reads the arguments and, when it is needed, standard input. An error
// means that standard input could not be read.
func readCall(inv Invocation) (request, *usageProblem, error) {
	if len(inv.Arguments) == 1 {
		switch inv.Arguments[0] {
		case "--help":
			return request{onlyText: helpText}, nil, nil
		case "--version":
			return request{onlyText: versionText()}, nil, nil
		}
	}
	command, ran, wrong := sortArguments(inv.Arguments)
	if wrong != nil {
		return request{}, wrong, nil
	}
	text, wrong, err := commandText(inv, command)
	if wrong != nil || err != nil {
		return request{}, wrong, err
	}
	ranAt, wrong := readRan(ran, inv.Now, inv.Zone)
	return request{question: engine.Question{CommandText: text, RanAt: ranAt, Now: inv.Now, Zone: inv.Zone}}, wrong, nil
}

// sortArguments finds the command and the value of --ran. Both are nil when they
// are not there. Of several problems it gives the first one in a fixed order.
func sortArguments(arguments []string) (command, ran *string, wrong *usageProblem) {
	var words []string // the unknown options too, because they belong to a command without quotes
	var unknown string
	var ofRan *usageProblem
	for i := 0; i < len(arguments); i++ {
		argument := arguments[i]
		name, value, attached := strings.Cut(argument, "=")
		switch {
		case argument == "--help" || argument == "--version":
			return nil, nil, &usageProblem{problem: argument + " works only by itself", help: seeHelp}
		case name == "--ran":
			if !attached && i+1 < len(arguments) && !strings.HasPrefix(arguments[i+1], "-") {
				i++
				value = arguments[i]
			}
			switch {
			case ofRan != nil:
			case ran != nil:
				ofRan = &usageProblem{problem: "--ran is given twice", help: seeHelp}
			case value == "":
				ofRan = &usageProblem{problem: "--ran needs a value", help: ranForms}
			}
			ran = &value
		default:
			if len(argument) > 1 && argument[0] == '-' && unknown == "" {
				unknown = argument
			}
			words = append(words, argument)
		}
	}
	switch {
	case unknown != "" && len(words) == 1:
		return nil, nil, &usageProblem{problem: "unknown option " + shortened(unknown), help: seeHelp}
	case unknown != "":
		return nil, nil, severalArguments(len(words))
	case ofRan != nil:
		return nil, nil, ofRan
	case len(words) > 1:
		return nil, nil, severalArguments(len(words))
	case len(words) == 1:
		return &words[0], ran, nil
	}
	return nil, ran, nil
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
