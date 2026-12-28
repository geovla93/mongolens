# MongoLens

MongoLens reads a MongoDB collection from wherever it is available and reports the structure its documents actually have.

## Language

**Shape**:
The fields, types and **Presence** observed in the documents of one collection.
_Avoid_: Schema, model, structure

**Schema**:
Rules someone declared for a collection, such as a MongoDB validator. MongoLens observes a **Shape** and never claims it is a **Schema**.
_Avoid_: Using this word for anything MongoLens infers

**Source**:
Anything MongoLens can read a collection from, such as a dump directory, an archive, a JSON export or a live database.
_Avoid_: Input, backup (a backup is only one kind of **Source**)

**Presence**:
How often a field appears among the objects that could contain it. A field inside an embedded object is measured against those embedded objects, not against all documents.
_Avoid_: Frequency, coverage, probability
