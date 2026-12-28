# MongoLens spec

MongoLens is a Go command-line tool that shows the shape of a MongoDB collection. It reads from a mongodump backup, a JSON export or a live database.

The project is also a way to practise Go and to work in open source, so it stays small. Terms such as **Shape**, **Source** and **Presence** are defined in [GLOSSARY.md](../GLOSSARY.md).

## Commands

| Command | Does |
|---|---|
| `mongolens inspect <source>` | Lists the collections in a source with their type and indexes. |
| `mongolens analyze <source> --ns shop.orders` | Prints the shape of one collection. |

`inspect` shows no document counts, because counting needs a full read.

| Flag | Applies to | Meaning |
|---|---|---|
| `--ns db.collection` | `analyze` | Selects a collection. Only required when the source holds more than one. |
| `--json` | both | Prints JSON instead of a table. The format may change between releases. |
| `--sample N` | `analyze`, live only | Reads N random documents. The default is 1,000. |
| `--all` | `analyze`, live only | Reads every document. Cannot be combined with `--sample`. |

Results go to stdout. Warnings and errors go to stderr. Exit codes are 0 for success, 1 for failure and 2 for wrong usage. Using a live-only flag on a file is wrong usage.

## Sources

A source is a path or a MongoDB URI. MongoLens detects the kind from the path and the first bytes, including gzip.

| Source | Notes |
|---|---|
| `.bson` file | One collection. |
| Dump directory | Either the root (`dump/`) or one database (`dump/shop/`). |
| JSON export | One document per line, or a single JSON array. |
| Archive | Read with our own parser. See [ADR 0001](adr/0001-write-our-own-archive-reader.md). |
| Live database | A `mongodb://` or `mongodb+srv://` URI, usually passed as `"$MONGODB_URI"`. |

- Files are always read in full.
- `mongodump` URL-encodes collection filenames and shortens long ones. Take the real name from `collectionName` in the matching `.metadata.json` file.
- Relaxed JSON exports lose some number types. For example, a small int64 reads back as int32. Report what the file says and note that integer types are approximate.
- Live reads use `$sample`. MongoDB scans the whole collection when N is 5% of it or more, so the help text says so.
- MongoLens never writes to the database and never prints the URI, even in errors.

Dumps hold no documents for a view by default, and time-series data is dumped in an internal bucket format. `inspect` lists both with their type. `analyze` refuses both when reading a dump and explains why. Live reads work normally.

## Counting rules

1. Presence is measured against the objects that could contain the field. A missing parent adds nothing to its children's counts.
2. A `null` counts as present and is its own type.
3. BSON types are reported exactly. Strings are never treated as dates or numbers.
4. Array elements are counted separately from the array, pooled across all documents. An array that is always empty has an unknown element type.
5. A key repeated within one object counts once and produces a warning.
6. Field names containing a dot stay distinct from nested fields.

### Worked example

```json
{"contact": {"email": "a@example.test"}, "tags": ["new"]}
{"contact": {"email": null}, "tags": []}
{"contact": {}}
```

- `contact` is present in 3 of 3 documents.
- `contact.email` is present in 2 of 3 `contact` objects, once as a string and once as null.
- `tags` is present in 2 of 3 documents. One array is empty and the other has one string element.

## Table output

```
sample_mflix.movies · 21,349 documents (all)

FIELD                   PRESENCE   TYPES
_id                       100%     objectId
cast                     98.3%     array
cast[]                             string
rated                    53.7%     string
tomatoes                 87.1%     object
tomatoes.critic          56.7%     object
tomatoes.critic.meter    99.4%     int32
year                      100%     int32 (21,314), string (35)
```

- The header states how many documents were read and whether they were a sample.
- `_id` comes first. Other fields are sorted by name.
- Type counts appear only when types are mixed.
- `100%` means every one. 99.99% never rounds up to it.
- An object with over 100 distinct keys gets one summary line, such as `tier_and_details: 456 distinct keys`, instead of a row per key.

## Errors and limits

- A cut-off or corrupt source stops with an error and prints no shape, because partial counts mislead.
- A collection that does not exist is an error. An empty collection succeeds and reports zero documents.
- Documents over 16 MiB or nested more than 100 levels deep are errors.

## Code

`main.go` sits at the root, so `go install github.com/geovla93/mongolens@latest` works.

| Package | Job |
|---|---|
| `internal/source` | Reads documents. |
| `internal/shape` | Counts them. |
| `internal/render` | Prints the result. |

Every source returns documents as an `iter.Seq2[bson.Raw, error]`, so adding a source does not touch the counting code. Commands use Cobra. BSON decoding and live connections use the MongoDB Go driver v2.

## Testing

- A small made-up dataset, dumped with the real `mongodump` and committed. The archive fixtures must include one with interleaved collections, which needs a dump of several collections in parallel.
- Table output and JSON are compared with saved expected files.
- Go's built-in fuzzing feeds the readers malformed input. They must never panic.
- Live tests run only when a test database URI is set.

## Releases

| Version | Adds |
|---|---|
| v0.1 | `.bson` files, dump directories and both commands |
| v0.2 | JSON exports |
| v0.3 | Archives |
| v0.4 | Live connections |

GitHub Actions runs tests and linting on every push. Tagging a version makes GoReleaser publish macOS and Linux binaries for arm64 and amd64. The license is MIT.

### v0.1 milestones

| Milestone | Done when |
|---|---|
| Project skeleton | `mongolens --help` lists both commands, and CI runs on every push. |
| Read a `.bson` file | Every document in a fixture is returned. Cut-off, corrupt and oversized input returns an error. |
| Count a shape | The worked example passes, along with mixed types, nested arrays, dotted names, repeated keys and the depth limit. |
| Print a shape | `analyze` on a `.bson` file matches the saved table and JSON output. |
| Dump directories | `inspect` lists a real dump, plain and gzipped. `analyze --ns` selects from it. Views and time-series collections are refused. |
| Release | README and license are in place, and tagging v0.1.0 publishes the binaries. |

## Deferred

- Homebrew. It needs a separate tap repository and token, and a decision on unsigned macOS binaries.
- `head`, `extract`, `diff` and code generation.
- Finding the individual documents behind an unusual shape.
- A stable JSON format.
- A limit on the number of distinct fields.
