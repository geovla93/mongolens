// Made-up data behind orders.bson. To rebuild the fixture, run from this directory:
//
//   docker run -d --rm --name mongolens-fixture -v "$PWD":/work mongo:8.0
//   docker exec mongolens-fixture mongosh --quiet shop /work/orders.js
//   docker exec mongolens-fixture mongodump --quiet -d shop -c orders -o /tmp/dump
//   docker cp mongolens-fixture:/tmp/dump/shop/orders.bson orders.bson
//   docker stop mongolens-fixture

db.orders.insertMany([
  {
    _id: ObjectId("65a000000000000000000001"),
    placedAt: ISODate("2024-01-15T09:30:00Z"),
    total: Decimal128("19.99"),
    items: [
      { sku: "MUG-1", sizes: [1, 2] },
      { sku: "PEN-7", sizes: [] },
    ],
  },
  {
    _id: ObjectId("65a000000000000000000002"),
    placedAt: ISODate("2024-02-01T00:00:00Z"),
    total: Decimal128("5.00"),
    items: [],
  },
  {
    _id: ObjectId("65a000000000000000000003"),
    placedAt: null,
    total: Decimal128("120.50"),
    items: [{ sku: "BAG-3", sizes: [40] }],
  },
]);
