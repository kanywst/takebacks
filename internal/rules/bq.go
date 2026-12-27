package rules

import "time"

const (
	bigQueryDocs       = googleCloudDocs + "bigquery/docs/"
	bigQueryReference  = bigQueryDocs + "reference/bq-cli-reference"
	bigQueryTables     = bigQueryDocs + "restore-deleted-tables"
	bigQueryDatasets   = bigQueryDocs + "restore-deleted-datasets"
	bigQueryTimeTravel = bigQueryDocs + "time-travel"
	bigQueryTable      = bigQueryDocs + "reference/rest/v2/tables"

	bqShowUsage = "bq show [FLAGS] [RESOURCE]"
)

func bqRm() Rule {
	const (
		table     = "--table"
		dataset   = "--dataset"
		recursive = "--recursive"
	)
	when := func(o Outcome, tests ...Test) Outcome {
		o.AppliesWhen = tests
		return o
	}
	return Rule{
		CommandName: "bq rm",
		VendorTool:  "bq",
		VendorName:  "Google Cloud",
		ActsOnline:  Yes,
		// A bq option without a value can be given as --name=false or --noname. The
		// rule does not know these forms, so they get no answer.
		Options: []Option{
			choosingSwitch(table, "-t"),
			choosingSwitch(dataset, "-d"),
			choosingSwitch(recursive, "-r"),
			harmlessSwitch("--force", "-f"),
			bqPlace("--project_id", "project"),
			bqPlace("--location", ""),
		},
		Things: ThingSource{
			Kind: "BigQuery table or dataset", TakenFrom: Words, Min: 1, Max: 1,
			Patterns:        []string{"<project>:<name...>", "<name...>"},
			SignsNotCovered: "$", // names a partition of a table
		},
		SupportsDoubleDash: No,
		JoinsShortOptions:  No,
		WorseOption:        Exists,
		Outcomes: []Outcome{
			when(Outcome{CaseName: "a table and everything in a dataset", WayBack: NotCertain}, optionPresent(table), optionPresent(recursive)),
			when(Outcome{CaseName: "a table and a dataset", WayBack: NotCertain}, optionPresent(table), optionPresent(dataset)),
			when(bqDataset("a dataset with everything in it"), optionPresent(recursive)),
			when(bqDataset("a dataset"), optionPresent(dataset)),
			when(bqTable(), optionPresent(table)),
			// The name alone does not say what it is.
			{CaseName: "neither a table nor a dataset is asked for", WayBack: NotCertain},
		},
	}
}

// bqPlace is an option that stands before the subcommand.
func bqPlace(name, valueName string) Option {
	option := carriedPlace(name)
	option.Position, option.ValueName = BeforeSubcommand, valueName
	return option
}

func bqPeriod() *Period {
	const day = 24 * time.Hour
	return &Period{Shortest: 2 * day, Longest: 7 * day}
}

func bqPeriodClaim() Claim {
	return Claim{
		Kind: PeriodClaim, SourceHeading: "the period", AppliesWhen: Always,
		Evidence: []Evidence{
			onDecember28(bigQueryTables, "The time travel window can have a duration between two and seven days."),
			onDecember28(bigQueryTimeTravel, "A deleted table or dataset uses the time travel window duration that was in effect at the time of deletion."),
			onDecember28(bigQueryDocs+"reference/rest/v2/datasets", "The value can be from 48 to 168 hours (2 to 7 days). The default value is 168 hours if this is not set."),
		},
	}
}

func bqSupportClaim() Claim {
	return Claim{
		Kind: WayBackClaim, SourceHeading: "what support can do", AppliesWhen: WhenOver,
		Evidence: []Evidence{
			onDecember28(bigQueryTables, "After the time travel window has passed, BigQuery provides a fail-safe period where the deleted data is automatically retained for an additional seven days."),
			onDecember28(bigQueryTimeTravel, "Data is recoverable at the table level from the point in time represented by the timestamp of when that data was deleted."),
			onDecember28(bigQueryTimeTravel, "To recover a table from fail-safe storage, contact Cloud Customer Care to request fail-safe recovery access for your dataset"),
		},
	}
}

func bqTable() Outcome {
	name := wholeName("<table>")
	noExternal := onDecember28(bigQueryTables, "You can't restore a deleted external table directly.")
	return Outcome{
		CaseName: "a table",
		WayBack:  OnlyIf,
		Claims: []Claim{
			{
				Kind: SetupCondition, Wording: "it was a standard table, not a view or an external table",
				SourceHeading: "it can be undone if it was a standard table", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember28(bigQueryTables, "You can restore a deleted table within the time travel window specified for the dataset"),
					onDecember28(bigQueryReference, "To delete a table or view, set to true."),
					noExternal,
				},
			},
			bqPeriodClaim(),
			{
				Kind: Loss, Wording: "its permissions, its tags and its partitioning", SourceHeading: "what is always lost", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember28(bigQueryTables, "When you restore a table from historical data, tags from the source table aren't copied to the destination table. Table partitioning information also isn't copied to the destination table."),
					onDecember28(bigQueryDocs+"managing-tables", "Deleting a table also deletes any permissions associated with this table."),
				},
			},
			{
				Kind: Loss, Wording: "all of it, if it was a view, a materialized view, an external table or an Iceberg table",
				SourceHeading: "lost if it was something else", AppliesWhen: IfConditionFails,
				Evidence: []Evidence{
					noExternal,
					onDecember28(bigQueryTables, "If you delete a materialized view, you must recreate it."),
					onDecember28(bigQueryDocs+"managing-views", "Deleting a view cannot be undone."),
					onDecember28(bigQueryDocs+"biglake-iceberg-tables-in-bigquery", "Iceberg managed tables don't support table copies or CREATE TABLE COPY statements."),
					onDecember28(bigQueryTable, "Specifies the configuration of a BigQuery table for Apache Iceberg."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "what the undo does", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember28(bigQueryTables, "where TIME is the number of milliseconds since the Unix epoch."),
					onDecember28(bigQueryTables, "If you delete a table and then create a new table with the same name, you can restore data from the original deleted table"),
					onDecember28(bigQueryReference, "To disallow overwriting the destination table, if it exists, set to true."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "who can undo it", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember28(bigQueryTimeTravel, "If a table has, or has had, row-level access policies, only a principal that is granted the bigquery.rowAccessPolicies.overrideTimeTravelRestrictions permission can access historical data for the table."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the new table can go by itself", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember28(bigQueryDocs+"managing-tables", "If you set the expiration when the table is created, the dataset's default table expiration is ignored."),
				},
			},
			{
				Kind: Loss, Wording: "the table", SourceHeading: "what is lost when the time is over", AppliesWhen: WhenOver,
				Evidence: []Evidence{
					onDecember28(bigQueryTables, "Once the fail-safe period has passed, it isn't possible to restore a table using any method, including opening a support ticket."),
				},
			},
			bqSupportClaim(),
		},
		Period: bqPeriod(),
		UndoSteps: []UndoStep{{Command: &CommandTemplate{
			Text: "bq cp --no_clobber <table>@<time-before> <new-table>",
			Placeholders: []Placeholder{
				name, {Name: "<time-before>", FilledFrom: Person}, {Name: "<new-table>", FilledFrom: Person},
			},
			IsReadOnly:      No,
			CommandEvidence: onDecember28(bigQueryReference, "bq cp [FLAGS] SOURCE_TABLE DESTINATION_TABLE"),
		}}},
		Checks: []Check{
			{
				Text:   `is "type" "TABLE", and is there no "biglakeConfiguration"? A view, a materialized view, an external table and an Iceberg table cannot be restored`,
				Moment: BeforeRun,
				Command: readingWith(
					"bq show --format=prettyjson <table>", onDecember28(bigQueryReference, bqShowUsage),
					onDecember28(bigQueryTable, "VIEW: A virtual table defined by a SQL query."), name,
				),
			},
			{Moment: AfterRun},
		},
		Notes: []Note{
			{
				Text:      `"maxTimeTravelHours" of its dataset is the time in hours. That is 168, which are 7 days, unless somebody changed it`,
				ShownWhen: WhenRanMissing,
			},
			{Text: "the time in the undo is in milliseconds since 1970, and the table has to be there at that time", ShownWhen: NoteUntilOver},
			{Text: "the new table can have the old name, as long as no table has it", ShownWhen: NoteUntilOver},
			{Text: "if the table had row-level access policies, only somebody with a special right can restore it", ShownWhen: NoteUntilOver},
			{
				Text:      "if the dataset deletes its tables after a set time, it deletes the new table too, unless that one gets a time of its own",
				ShownWhen: NoteUntilOver,
			},
			{Text: "in the 7 days after that, Google Cloud Customer Care can perhaps still help to restore it", ShownWhen: NoteWhenOver},
		},
		Tried: Tried{State: NotOnARealAccount},
	}
}

func bqDataset(caseName string) Outcome {
	const definitions = bigQueryDocs + "reference/standard-sql/data-definition-language"
	show := readingWith(
		"bq show --format=prettyjson <dataset>", onDecember28(bigQueryReference, bqShowUsage),
		onDecember28(bigQueryDocs+"listing-datasets", "The output displays the dataset's information such as access control, labels, and location."),
		wholeName("<dataset>"),
	)
	losesTheUndo := onDecember28(bigQueryDatasets, "If you delete a dataset and then create a new dataset with the same ID, you lose the ability to undelete the original dataset.")
	onlyWithin := onDecember28(bigQueryDatasets, "You can only restore datasets that are within your time travel window.")
	undrop := onDecember28(definitions, "UNDROP SCHEMA [IF NOT EXISTS] [project_name.]dataset_name")
	return Outcome{
		CaseName: caseName,
		WayBack:  OnlyIf,
		Claims: []Claim{
			{
				Kind: WayBackClaim, SourceHeading: "it can be undone", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onlyWithin,
					onDecember28(bigQueryReference, "To delete a dataset and any tables, table data, or models in it, set to true."),
				},
			},
			{
				Kind: EarlyEndCondition, Wording: "no new dataset has its name yet", SourceHeading: "a new dataset with its name ends it", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					losesTheUndo,
					onDecember28(bigQueryDatasets, "Only the most recent dataset for a given dataset ID can be restored."),
				},
			},
			bqPeriodClaim(),
			{
				Kind: Loss, Wording: "its tags, and the links that other projects have to it as a linked dataset. They have to subscribe again",
				SourceHeading: "what is always lost", AppliesWhen: Always,
				Evidence: []Evidence{
					onDecember28(bigQueryDatasets, "Business tags aren't restored when you perform this action. You must manually refresh materialized views and reauthorize authorized views, authorized datasets, and authorized routines."),
					onDecember28(bigQueryDatasets, "References to a deleted dataset in linked datasets aren't restored when you perform this action."),
					onDecember28(bigQueryDatasets, "Subscribers must subscribe again to manually restore the links."),
				},
			},
			{
				Kind: Loss, Wording: "the dataset and everything in it, if a new dataset has its name",
				SourceHeading: "lost if a new dataset has its name", AppliesWhen: IfConditionFails,
				Evidence: []Evidence{
					losesTheUndo,
					onDecember28(bigQueryDatasets, "However, you still might be able to recover specific tables from the deleted dataset"),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "after the undo", AppliesWhen: UntilOver,
				Evidence: []Evidence{
					onDecember28(bigQueryDatasets, "A BigQuery CDC-enabled table doesn't resume background apply jobs when restored as part of an undeleted dataset."),
					onDecember28(bigQueryDatasets, "Once a dataset is undeleted it cannot be deleted within the next seven days."),
				},
			},
			{
				Kind: WayBackClaim, SourceHeading: "the undo is a preview", AppliesWhen: UntilOver,
				Evidence: []Evidence{onDecember28(definitions, `Pre-GA features are available "as is" and might have limited support.`)},
			},
			{
				Kind: Loss, Wording: "the dataset and everything in it", SourceHeading: "what is lost when the time is over", AppliesWhen: WhenOver,
				Evidence: []Evidence{onlyWithin},
			},
			bqSupportClaim(),
		},
		Period: bqPeriod(),
		UndoSteps: []UndoStep{{
			Sentence:      `run the SQL statement "UNDROP SCHEMA" with the name of the dataset, in the location where the dataset was`,
			SourceHeading: "the undo", Evidence: &undrop,
		}},
		Checks: []Check{{Text: "does this say that there is no such dataset?", Moment: AfterRun, Command: show}},
		Notes: []Note{
			{
				Text:      `before the run, "maxTimeTravelHours" in this is the time in hours. That is 168, which are 7 days, unless somebody changed it:`,
				ShownWhen: WhenRanMissing, Command: show,
			},
			{
				Text:      "if this finds a dataset after the run, a new one has the name, and the old one cannot be restored as a whole any more:",
				ShownWhen: NoteUntilOver, Command: show,
			},
			{
				Text:      "if a new dataset had the name and was deleted too, the undo brings back that one. Perhaps single tables of the old one can still be recovered",
				ShownWhen: NoteUntilOver,
			},
			{
				Text:      "after the undo, authorize its views, datasets and routines again and refresh its materialized views. Tables with change data capture do not go on by themselves",
				ShownWhen: NoteUntilOver,
			},
			{Text: "the undo is a preview feature, which may have limited support", ShownWhen: NoteUntilOver},
			{Text: "a restored dataset cannot be deleted again for 7 days", ShownWhen: NoteUntilOver},
			{Text: "in the 7 days after that, Google Cloud Customer Care can perhaps still help to restore single tables of it", ShownWhen: NoteWhenOver},
		},
		Tried: Tried{State: NotOnARealAccount},
	}
}
