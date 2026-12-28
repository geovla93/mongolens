# Write our own mongodump archive reader

MongoLens reads mongodump archives with its own parser instead of importing `common/archive` from MongoDB's `mongo-tools`. The format is documented and has a single version, 0.1, while the official package is tied to mongo-tools' internal packages and its module requires the AWS and Azure SDKs. Learning Go is also a goal of this project, and the parser is a useful part to write by hand.

## Consequences

We must test against archives produced by real `mongodump` versions, because we will not inherit upstream fixes if the format changes.
