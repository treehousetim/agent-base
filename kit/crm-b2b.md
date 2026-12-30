<!-- require: kit/crm -->
<!-- when: working on companies, their contacts, or opportunities such as bids and quotes -->
# CRM for selling to businesses

- Company: the company record carries the lifecycle stage and the owner. A person has neither of their own.
- Contacts: a person links to a company through a row holding their role, a start date and an end date. When someone leaves, end the link; never delete it or move their history.
- Opportunities: each bid, quote or project is its own record under the company, with a value, an expected close date, a pipeline stage and the job site or delivery address.
- Outcome: closing an opportunity as lost requires a reason from a table of reasons, and the competitor when known.
- People on an opportunity: link contacts to it with their part in the decision, such as estimator, approver or accounts payable.
- Timeline: the company view shows the activity of all its contacts and opportunities. An activity logged against a contact or an opportunity is never copied to the company.
- Company duplicates: match on the website's domain and on the name with legal suffixes such as `Inc`, `LLC` and `Ltd` removed.
- Parent companies: a company can name a parent. Reports total by parent only when asked to; each branch keeps its own stage and owner.
- Repeat business: a won opportunity doesn't close the company. Win rate and value are reported per company across all its opportunities.
