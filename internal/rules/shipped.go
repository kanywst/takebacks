package rules

import "time"

// Shipped gives the rules that are part of the program.
func Shipped() Catalogue {
	return New(
		awsKMSScheduleKeyDeletion(),
		awsS3Rm(),
		awsSQSPurgeQueue(),
		dockerVolumeRm(),
		ghRepoArchive(),
	)
}

// onDecember27 makes the evidence for a quote that was found on its page, letter
// for letter, on 2026-12-27.
func onDecember27(page, quote string) Evidence {
	return Evidence{Quote: quote, Page: page, CheckedOn: december27()}
}

func december27() Date {
	return Date{Year: 2026, Month: time.December, Day: 27}
}
