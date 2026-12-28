# Bug hunting

- While testing or hunting for bugs, record each bug and don't fix it.
- Write them to `bugs-<YYYYMMDD-HHMM>.md`, one file per session. One line per bug: where, what happens, how to reproduce.
- Group the bugs by root cause, so one change fixes the group. For each cause, search the code for other instances and list them.
- When a cause is a mistake that could be made again, add it to `defect-patterns.md`: the pattern, why it fails, what to write instead. Read that file before writing code.
