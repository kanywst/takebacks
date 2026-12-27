package rules

import "slices"

// withName gives the same rule for another documented name of the command. Only
// the name differs, and each outcome says where the documentation has it.
func withName(rule Rule, name string, evidence ...Evidence) Rule {
	rule.CommandName = name
	rule.Outcomes = slices.Clone(rule.Outcomes)
	for i := range rule.Outcomes {
		rule.Outcomes[i].Claims = append(slices.Clone(rule.Outcomes[i].Claims), Claim{
			Kind: WayBackClaim, SourceHeading: "the name of the command", AppliesWhen: Always, Evidence: evidence,
		})
	}
	return rule
}
