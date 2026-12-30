<!-- require: kit/crm -->
<!-- when: working on customers, their purchases, referrals, or automated texts, calls and reminders -->
# CRM for selling to consumers

- Person: the person record carries the lifecycle stage and the owner. Don't create a company record for an individual.
- Shared details: two people can share a phone number, an email or an address. A match on one of them offers a merge and never blocks creating the second person.
- Purchases: each quote, booking or order is its own record with a pipeline stage. A second purchase is a new record, never the first one reopened.
- Stage direction: a customer's lifecycle stage never moves back to lead. Lapsed is a stage of its own.
- Customer value: total spent, number of purchases and the date of the last one are computed from the purchase records, never typed in or stored on the person by hand.
- Lapsed customers: a list shows every customer whose last purchase is older than a set number of days, with that number held in settings.
- Referrals: a referral is a link from the new person to the person who sent them, saved as their first source.
- Quiet hours: automated texts and calls go out only between set hours in the person's own time zone. A message due outside them waits for the next window.
- Reminders: an appointment reminder or follow-up is sent once per event. Record each send so a retry or a rescheduled job can't send it twice.
