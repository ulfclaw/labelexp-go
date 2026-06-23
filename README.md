# labelexp-go

I built this small exporter to turn labeled JSONL files into a CSV I can open in a spreadsheet during review. It is a learning project, so the code sticks to the Go standard library and keeps each step visible.

## What it does
- reads one JSON object per line from a `.jsonl` file
- expects `id`, `text`, `labels`, `schema`, and `score` fields
- joins labels with `|` and removes duplicates
- writes a header row plus one row per record
- uses `encoding/csv` so commas and quotes survive review

## Try it
```sh
go install github.com/ulfclaw/labelexp-go@latest
labelexp data.jsonl --out review.csv
```

Input sample:
```json
{"id":"r1","text":"good, fast","labels":["tone","tone"],"schema":"review-v1","score":0.91}
```

Output sample:
```csv
id,text,labels,schema,score
r1,"good, fast",tone,review-v1,0.91
```

## Edge cases I check
- blank lines are skipped
- malformed JSON reports the line number
- missing `id` is an error so rows stay traceable
- duplicate labels are removed but their first spelling is kept
- an empty input still writes the CSV header

## Tests
```sh
go test ./...
```

## Notes
This is not a schema validator. It assumes the review pipeline already produced clean labels, and it only formats the data for a quick pass. If the JSONL shape changes, update `internal/labelio/jsonl.go` and the tests together.
