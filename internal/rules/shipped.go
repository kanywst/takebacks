package rules

import "time"

// Shipped gives the rules that are part of the program.
func Shipped() Catalogue {
	return New(
		awsCognitoDeleteUserPool(),
		awsDynamoDBDeleteTable(),
		awsEC2DeleteSnapshot(),
		awsEC2DeleteVolume(),
		awsEC2DeregisterImage(),
		awsEC2TerminateInstances(),
		awsKMSScheduleKeyDeletion(),
		awsLogsDeleteLogGroup(),
		awsOrganizationsCloseAccount(),
		awsRDSDeleteDBInstance(),
		awsS3Rb(),
		awsS3Rm(),
		awsSecretsManagerDeleteSecret(),
		awsSQSPurgeQueue(),
		azAdAppDelete(),
		azGroupDelete(),
		azKeyVaultDelete(),
		azKeyVaultSecretDelete(),
		bqRm(),
		dockerComposeDown(),
		dockerVolumeRm(),
		gcloudIAMServiceAccountsDelete(),
		gcloudKMSKeysVersionsDestroy(),
		gcloudProjectsDelete(),
		gcloudSecretsDelete(),
		gcloudSQLInstancesDelete(),
		gcloudStorageRm(),
		ghRepoArchive(),
		ghRepoDelete(),
		gitBranch(),
		gitClean(),
		gitPush(),
		gitReset(),
		gitStashClear(),
		gitStashDrop(),
		helmUninstall(),
		kubectlDeleteNamespace(),
		namespaceNamed("namespaces"),
		namespaceNamed("ns"),
		kubectlDeletePvc(),
		claimNamed("persistentvolumeclaim"),
		claimNamed("persistentvolumeclaims"),
		npmUnpublish(),
		railwayVolumeDelete(),
		railwayVolumeNamed("volume", "remove"),
		railwayVolumeNamed("volume", "rm"),
		railwayVolumeNamed("volumes", "delete"),
		railwayVolumeNamed("volumes", "remove"),
		railwayVolumeNamed("volumes", "rm"),
		rm(),
		terraformDestroy(),
		terraformStateRm(),
	)
}

// onDecember27 makes the evidence for a quote that was found on its page, letter
// for letter, on 2026-12-27.
func onDecember27(page, quote string) Evidence {
	return Evidence{Quote: quote, Page: page, CheckedOn: Date{Year: 2026, Month: time.December, Day: 27}}
}

func onDecember28(page, quote string) Evidence {
	return Evidence{Quote: quote, Page: page, CheckedOn: Date{Year: 2026, Month: time.December, Day: 28}}
}

// december27 is a day on which a person read a page. It stays when the quotes are
// checked again.
func december27() Date {
	return Date{Year: 2026, Month: time.December, Day: 27}
}
