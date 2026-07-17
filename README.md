# schemainfer

Reads newline-delimited JSON records and prints a JSON Schema draft-07
document that describes all of them. Handy when you have a pile of JSONL
logs and want a starting schema before editing it by hand.

## Quick start

go build -o schemainfer .
./schemainfer samples.jsonl --out schema.json

Input sample (samples.jsonl):

```json
{"id":1,"shell":"bash","tags":["login"]}
{"id":2,"shell":"zsh","tags":[],"active":true}
```

Output (schema.json):

```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": ["object"],
  "properties": {
    "active": {"type": ["boolean"]},
    "id": {"type": ["integer"], "minimum": 1, "maximum": 2},
    "shell": {"type": ["string"], "enum": ["bash", "zsh"]},
    "tags": {"type": ["array"], "items": {"type": ["string"]}}
  },
  "required": ["id", "shell", "tags"]
}
```

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--out PATH` | stdout | write the schema to PATH |
| `--title TEXT` | empty | value for the schema `title` field |
| `--version` | off | print the version and exit |
| `--help` | off | print usage and exit |

Pass `-` as the input path to read JSONL from stdin.

## Inference rules

- Types are collected across every record, so a field can end up with more than one.
- Integer and fractional numbers collapse to `number`.
- Keys present in every object are listed in `required`.
- String fields with six or fewer distinct values get an `enum`.
- Blank lines and lines starting with `#` are skipped.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | schema written |
| 1 | input could not be read or parsed |
| 2 | flag parsing failed |

## Tests

go test ./...
