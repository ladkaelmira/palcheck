# palcheck

Small Go CLI for checking palindrome candidates without caring about case or punctuation.

## Why

Logs and CSV exports often contain labels like `A man, a plan, a canal: Panama`. This keeps the check boring and scriptable.

## Behavior

- Folds case with Unicode-aware lowercasing.
- Keeps letters and digits; drops spaces, punctuation, and symbols.
- Empty normalized text counts as a palindrome.
- Multiple candidates are processed in order.
- `-quiet` prints only palindromes.
- `-csv path` writes input, normalized, palindrome columns.

## Usage

```sh
go install github.com/ladkaelmira/palcheck@latest
palcheck "A man, a plan, a canal: Panama" "a-man-a-plan"
```

Output is one line per candidate:

```text
A man, a plan, a canal: Panama amanaplanacanalpanama yes
a-man-a-plan amanaplan no
```

CSV export:

```sh
palcheck -csv report.csv "No lemon, no melon"
```

## Edges

- Non-Latin letters are normalized with Go's `unicode` tables.
- Digits count as content, so `12321` passes and `12-31` does not.
- Exit code is 2 for missing candidates or flag errors; 1 for CSV write failures.
- No normalization step tries to strip accents; `café` stays `café`.

## Tests

```sh
go test ./...
```
