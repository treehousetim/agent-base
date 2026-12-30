<!-- require: kit/transactions -->
<!-- when: working on statement file imports, bank feeds or bank connections, matching or removing duplicate imported transactions, or payee renaming rules -->
# Bank imports and feeds

- Bank fields: the description, amount, date and transaction ID the bank sent are stored as received, in their own columns. A re-import or feed update writes only those columns and the pending flag, never the payee, splits or notes a person set.
- Signs: each import source states its own sign convention, and amounts are converted on the way in.
- IDs: store the source's transaction ID (`FITID` in OFX), unique within the account and source. An ID that arrives again with the same amount is an update; with a different amount it is held for review.
- No IDs: a file with no IDs, or an account the person marks as having unstable IDs, uses a fingerprint of account, date, amount, normalised description and the row's count among identical rows in that file. Two identical purchases on one day both import, and the same file imported twice adds nothing.
- Manual entries: an imported transaction takes over a hand-entered one in the same account with the same amount, dated within a number of days held in settings, and adds no second row. With more than one candidate, ask the person. A match can be undone, which restores both rows.
- Pending: a pending transaction carries a flag and can't be reconciled. When the feed replaces it with a posted one under a new ID, the person's payee, splits and notes move to the posted row.
- Dropped: a pending transaction the feed removes with no replacement is deleted only if no person changed it. Otherwise it is kept and flagged as dropped by the bank.
- Changed amounts: a feed change to a reconciled transaction, or to the amount of a split one, is saved in the bank columns and flagged for review, never applied.
- Feed sync: read every page of a sync, then apply its changes and save the cursor in one database transaction. A failed sync starts again from the saved cursor.
- Deleted: when a person deletes an imported transaction, keep its bank ID or fingerprint, so the next import doesn't bring it back.
- Renaming rules: a rule is a row that maps a bank description to a payee and a category. It is applied on import and never to a transaction the person has changed.
- Transfers: two imported rows are linked as a transfer only when the person confirms it or a rule they made says so.
- Batches: every file import is a record with its source, time and row counts, and each transaction names the import that created or changed it. The person confirms the account, date format and sign on a preview before anything is saved, and an import can be undone as a whole.
- Bank balance: a balance the bank reports is saved with its date beside the computed one, for comparison only.
- Bank sign-in: never ask for or store the person's bank password. Connect through the bank's or the aggregator's own consent screen and store only the token it issues, encrypted. Disconnecting revokes the token at the provider and keeps the transactions.
