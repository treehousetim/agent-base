<!-- when: storing, calculating, converting or showing an amount of money, a price, a balance or an exchange rate -->
# Money

- Amounts: an amount is a whole number of the currency's smallest unit, in a 64-bit integer column, with its currency code beside it. USD 12.34 is `1234` and 1 BTC is `100000000`. Never a float or a decimal column.
- Currencies: a currency is a row with its code and its scale, the number of decimal places: 2 for USD, 0 for JPY, 8 for BTC. Code reads the scale from the row and never holds it, and the scale never changes once an amount is stored in that currency.
- Large scales: before adding a currency whose amounts can pass a 64-bit integer, such as one with 18 decimal places, raise it with the person.
- Arithmetic: add, subtract and compare the integers, and only when the currency codes match. A total across currencies is one figure for each currency.
- Multiplying: a quantity, rate or percentage is a decimal, never a float. Round the result to a whole unit once, at the end, with the rounding mode held in settings.
- Splitting: an amount divided into parts gives whole units that add up to it exactly, with the leftover units going one each to the largest parts.
- Finer prices: a unit price that needs more decimal places than its currency has is an integer with its own scale stored beside it, and the amount charged is rounded to the currency's unit.
- Input: parse what a person types straight to the integer, using the currency's scale, without passing through a float. Reject more decimal places than the scale.
- Display: turn the integer into a decimal string only to show it, using the currency's scale and the reader's locale.
- APIs: send and accept an amount as the integer with its currency code, never as a decimal number. Send it as a string where it can pass 2^53.
- Exchange rates: a rate is a decimal stored with both currency codes, its source and its date. A converted amount stores the original amount, the rate and the result, and is never worked out again from a later rate.
