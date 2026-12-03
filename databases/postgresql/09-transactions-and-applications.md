# Transactions, concurrency, and JavaScript

Atomicity groups changes into a single commit or rollback. Consistency depends on constraints and correct application logic. Isolation controls how concurrent transactions observe one another. Durability concerns preservation of committed changes across failures.

PostgreSQL's multiversion concurrency control (MVCC) gives a statement or transaction a snapshot of visible row versions. Updates create new versions. Vacuum reclaims space from obsolete versions once snapshots no longer need them. Idle open transactions can delay that cleanup.

| Isolation | Snapshot and concurrent behavior |
| --- | --- |
| Read Uncommitted | Behaves as Read Committed in PostgreSQL |
| Read Committed | Default. Each statement gets a fresh snapshot, so a later read may see newly committed data |
| Repeatable Read | A transaction uses a consistent snapshot. Some concurrent updates cause a serialization error |
| Serializable | Detects dependencies that could produce results impossible in serial execution and may abort a transaction |

## Prevent overselling with one statement

```sql
BEGIN;
UPDATE products
SET stock = stock - 2
WHERE sku = 'KB' AND stock >= 2
RETURNING stock;
ROLLBACK;
```

One returned row means stock was reserved inside the transaction. Zero rows means the SKU was absent or stock was insufficient. Under Read Committed, if a concurrent update modifies the row first, PostgreSQL rechecks the condition against the latest row version after waiting. Use `SELECT ... FOR UPDATE` when a multi-step calculation requires locking rows before changing them. Acquire multiple locks in a consistent order to reduce deadlocks.

Use `SAVEPOINT` and `ROLLBACK TO SAVEPOINT` to recover part of an open transaction. After an unhandled SQL error, roll back before reusing the connection. For SQLSTATE `40001` (serialization failure) or `40P01` (deadlock), retry the whole transaction with a bounded retry policy when the operation is safe to repeat. External side effects require their own idempotency strategy.

## Use a pooled client with parameters

This example uses the `pg` package with ES modules and a connection URL in `DATABASE_URL`. Call the function with a SKU and a positive integer quantity. Run it against the practice database to commit a stock change.

```javascript
import pg from 'pg';

const pool = new pg.Pool({ connectionString: process.env.DATABASE_URL });

export async function reserveStock(sku, quantity) {
  if (!Number.isSafeInteger(quantity) || quantity < 1 || quantity > 2147483647) {
    throw new RangeError('Quantity must be a positive PostgreSQL integer');
  }

  const result = await pool.query(
    `UPDATE postgres_study.products
     SET stock = stock - $2
     WHERE sku = $1 AND stock >= $2
     RETURNING stock`,
    [sku, quantity],
  );

  return result.rows[0]?.stock ?? null;
}
```

Use placeholders for data values. Choose dynamic identifiers from a fixed list of known names. One statement can use `pool.query` directly. For a business operation that reserves stock and inserts an order together, acquire one client with `pool.connect()`, issue `BEGIN`, run every statement on that client, commit on success, roll back on failure, and release it in `finally`. End the pool during application shutdown. PostgreSQL `numeric` values commonly arrive as strings in node-postgres, which preserves exact precision.

See the [PostgreSQL concurrency guide](https://www.postgresql.org/docs/current/mvcc.html) and [node-postgres transaction guide](https://node-postgres.com/features/transactions).
