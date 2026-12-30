<!-- require: kit/money -->
<!-- when: working on bank, card, cash or loan accounts, their transactions, transfers, splits, categories, payees or reconciling -->
# Accounts and transactions

- Accounts: an account has a type (current, savings, cash, credit card, loan) and one currency, and every transaction in it is in that currency. Its opening balance is a dated transaction. A closed account is archived with its transactions.
- Balances: a balance is the sum of the account's posted transactions, never a figure typed in or adjusted. Pending transactions are totalled beside it.
- Signs: a transaction has one signed amount, positive for money in and negative for money out, in every account type. A card or loan that is owed on has a negative balance.
- Splits: every transaction has one or more split rows that add up to its amount exactly. A split row holds a category or a transfer link, and reports read the split rows, never the transaction.
- Transfers: a move between two of the person's accounts is two transactions, one in each account, linked through a split row and deleted together. Each keeps its own date and amount, and a transfer row never counts as income or spending.
- Categories: a category is a row with an optional parent and an income or spending type. No category name appears in code, and a category with transactions is archived, never deleted.
- Payees: a payee is its own record, never text typed onto the transaction.
- Dates: a transaction date is a calendar date with no time and no zone. One entered by hand defaults to today in the person's time zone, held in settings.
- Home currency: a transaction in an account outside the person's home currency also stores its home-currency amount and the rate, fixed when it posts, and spending reports use that amount. The account's home-currency balance is its own balance at the report date's rate, never the sum of those amounts.
- Reconciling: a reconciliation records the account, the statement date, the statement's closing balance and the transactions it cleared. It completes only when its transactions and the earlier reconciled ones add up to that balance.
- Locked: a reconciled transaction can't be deleted, and its amount, date and account can't change, until a person reopens the reconciliation, which is recorded.
- Export: a person can export every account, transaction, split row, payee, category and reconciliation in an open format. Importing that export into an empty set gives the same balances.
