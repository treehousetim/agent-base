# PostgreSQL

- Names: every column is prefixed with its table's name, such as `orders_total_cents`.
- Keys: `bigint generated always as identity`, not `serial`.
- Text: `text`, not `varchar(n)`, unless the limit is a rule of the data. JSON is `jsonb`.
- Time: `timestamptz` for every timestamp, stored in UTC and converted for display with `AT TIME ZONE`. Never `timestamp` without a zone.
- Money: `bigint` in the smallest unit, or `numeric`. Never `money`, `real` or `double precision`.
- Columns are `NOT NULL` unless absence means something. Every reference is a foreign key, and a fixed set of values has a `CHECK` or a lookup table behind it.
- Index every foreign key column: PostgreSQL doesn't create one.
- A migration runs in one transaction, so a failure leaves nothing behind. `CREATE INDEX CONCURRENTLY` can't run in a transaction and gets a migration of its own.
- A date range from start to end, both included, is `>= start AND < end + interval '1 day'`.
- A filter on the right-hand table of a `LEFT JOIN` goes in `ON`. Put it in `WHERE` and the join becomes an inner join.
- Never sum across a join that repeats rows. Aggregate in a subquery, then join.
- A count over time includes its empty periods: join to `generate_series` so a day with nothing reads zero.
- Watch for:
  - `NOT IN` with a subquery that can return `NULL`: it matches nothing. Use `NOT EXISTS`.
  - Division between integers dropping the remainder.
  - Unquoted names are folded to lower case, so `userId` and `"userId"` are different columns.
