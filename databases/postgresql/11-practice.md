# PostgreSQL practice exercises

Load [setup.sql](setup.sql) as described in the [learning guide](README.md#start-here). In each `psql` session, set `search_path` to `postgres_study, public`. Start with an unchanged seed dataset.

## Find customers with no orders

```sql
SELECT c.name
FROM customers AS c
WHERE NOT EXISTS (
    SELECT 1 FROM orders AS o WHERE o.customer_id = c.id
);
```

Expected result is **Mira**. The correlated subquery checks each customer's ID.

## Calculate paid revenue by month in UTC

```sql
SELECT date_trunc('month', o.placed_at AT TIME ZONE 'UTC')::date AS month,
       SUM(i.quantity * i.unit_price) AS revenue
FROM orders AS o
JOIN order_items AS i ON i.order_id = o.id
WHERE o.status = 'paid'
GROUP BY 1
ORDER BY 1;
```

Expected results are **300.00** for January 2025 and **100.00** for February 2025. The query uses the historical unit price and excludes pending and cancelled orders.

## Find each customer's latest order

```sql
SELECT DISTINCT ON (customer_id) customer_id, id, status
FROM orders
ORDER BY customer_id, placed_at DESC, id DESC;
```

Expected order IDs are **4** and **5**. PostgreSQL's `DISTINCT ON` picks the first row in each group according to the requested ordering. To include customers with zero orders, join customers to this result with a left join.

## Observe a row lock with two sessions

1. In session A, run `BEGIN;` and `UPDATE products SET stock = stock - 1 WHERE sku = 'KB';`
2. In session B, run `SELECT stock FROM products WHERE sku = 'KB';` and expect **10**. Then run `UPDATE products SET stock = stock + 1 WHERE sku = 'KB' RETURNING stock;`. The update waits.
3. Run `ROLLBACK;` in A. Session B finishes and returns **11**. With default autocommit enabled in B, reset the exercise in B with `UPDATE products SET stock = stock - 1 WHERE sku = 'KB';`

The plain read sees the committed row version. The second writer must wait for the first writer's row lock to clear.

## Compare execution plans before and after an index

```sql
BEGIN;
EXPLAIN (ANALYZE, BUFFERS)
SELECT * FROM orders WHERE customer_id = 1;

CREATE INDEX orders_customer_id_idx ON orders (customer_id);
ANALYZE orders;

EXPLAIN (ANALYZE, BUFFERS)
SELECT * FROM orders WHERE customer_id = 1;
ROLLBACK;
```

Both executions return three rows. A sequential scan can remain cheaper after the index is available because the fixture contains only five orders. Compare estimated rows, actual rows, and buffers rather than assuming index creation changes the plan.
