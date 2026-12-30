<!-- when: working on people, leads, deals, the activity timeline, consent, or importing or merging contacts -->
# CRM

- People: one record per person from first contact to customer, with a lifecycle stage field. Never copy a lead into a separate customer record.
- Source: save the first source, campaign and landing URL when the record is created, and never overwrite them. Later visits and form fills go on the timeline.
- Stages: lifecycle and pipeline stages are rows in a table, each with an order and a won, lost or open type. No stage name appears in code.
- Stage history: every stage change writes a row with the record, the old stage, the new stage, who and when. Conversion rate and time in stage are computed from these rows, never from the current stage.
- Timeline: calls, texts, emails, notes and tasks are rows in one activity table linked to the person. A deal or company view filters that table; it has no activity table of its own.
- Inbound leads: never drop one. A submission that fails validation is saved with its raw input and flagged for review.
- First response: store when a new lead came in and when someone first replied, so speed to lead is a query.
- Follow-ups: a task has one owner and a due time. A list shows every open lead and open deal with no task due.
- Owner: every person and deal has one owner. A change of owner writes a timeline row.
- Phone and email: store phone numbers in E.164 and emails trimmed and lower-cased. Keep what the person typed in a second column.
- Duplicates: before creating a person, match on the normalised phone and email. Offer a match for merging; never merge without a person confirming.
- Merging: move the activities, deals and consent to the surviving record, and keep the merged record's ID resolving to it. An opt-out on either record survives the merge.
- Consent: one row per person and channel (email, SMS, phone) with the state, when it changed and how. Every send checks it at send time, automated and bulk sends included.
- Opt-outs: an unsubscribe link or a `STOP` reply takes effect without signing in, and is written before the reply is acknowledged.
- Imports: run the same normalising and duplicate matching as a form submission, and report the rows created, matched and rejected.
- Deleting: people and deals are archived, so reports keep their rows. An erasure request blanks the personal fields and keeps the row.
