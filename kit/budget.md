<!-- require: kit/transactions -->
<!-- when: working on budgets, budget periods, carried-over amounts, scheduled or recurring payments, or tax tags -->
# Budgets

- Budgets: one row for each category and period holds the budgeted amount. Spent and remaining are computed from split rows, never stored.
- Periods: ask the person how long a budget period is and which day it starts, and hold the answers in settings.
- Carry-over: ask the person whether unspent and overspent amounts carry into the next period. A carried amount is computed from the earlier periods.
- Other currencies: spending in an account outside the home currency counts at the transaction's stored home-currency amount.
- Schedules: a recurring payment is a schedule record with an RFC 5545 rule. Its future occurrences are computed, and never count in a balance, a spent figure or a report of actuals.
- Occurrences: entering or matching an occurrence creates or links one real transaction, at most one for each schedule and occurrence date.
- Tax tags: ask the person which tax tags and reports they need and when their tax year starts. Tags are rows set on split rows, and the year start is held in settings. Never decide in code what is deductible.
