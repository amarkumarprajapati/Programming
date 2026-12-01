# Advanced queries and stored code

## Subqueries, CTEs, and window functions

Use `EXISTS` when you need to know whether at least one matching row exists. Use `NOT EXISTS` for an anti-join, especially when the subquery could return nulls. A common table expression (CTE) gives a query stage a name. A recursive CTE starts with an anchor and repeatedly applies its recursive term until no rows remain. For graphs with cycles, track visited nodes or use a `CYCLE` clause.

```sql
WITH paid_totals AS (
    SELECT o.customer_id, o.id, o.placed_at,
           SUM(i.quantity * i.unit_price) AS total
    FROM orders AS o
    JOIN order_items AS i ON i.order_id = o.id
    WHERE o.status = 'paid'
    GROUP BY o.customer_id, o.id, o.placed_at
)
SELECT customer_id, id, total,
       SUM(total) OVER (
           PARTITION BY customer_id ORDER BY placed_at, id
           ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW
       ) AS running_total
FROM paid_totals
ORDER BY customer_id, placed_at, id;
```

Expect Asha's running total to go from 100 to 200 and Dev's to be 200. Grouping produces one row per order here. The window then calculates across those rows while retaining each order. `ROW_NUMBER` gives every row a distinct position, `RANK` leaves gaps after ties, and `DENSE_RANK` keeps ranks consecutive. `LAG` and `LEAD` read neighboring rows within a partition.

`UNION ALL` concatenates results. `UNION`, `INTERSECT`, and `EXCEPT` deduplicate by default. Both inputs need the same number of columns with compatible types. `LATERAL` lets a subquery in `FROM` use columns from preceding items, which makes it useful for top-N-per-parent lookups.

## JSONB, arrays, ranges, and search

```sql
SELECT sku, attributes ->> 'category' AS category
FROM products
WHERE attributes @> '{"wireless":true}'::jsonb;
```

Expect `MS`. The `->` operator returns JSON, `->>` returns text, and `@>` tests containment. JSONB supports flexible attributes and GIN indexing. Give data that needs foreign keys, stable types, or frequent joins dedicated columns.

| Feature | Example | Use |
| --- | --- | --- |
| Typed arrays | `'sale' = ANY(ARRAY['sale', 'new'])` | Small collections of values with the same type |
| Ranges | `daterange(DATE '2025-01-01', DATE '2025-02-01') @> DATE '2025-01-15'` | Containment and overlap checks for dates or other ordered values |
| Text search | `to_tsvector('english', name) @@ plainto_tsquery('english', 'keyboards')` | Language-aware token matching and ranking |
| UUIDs | `gen_random_uuid()` | Identifiers that multiple systems can generate independently |
| Domains | `CREATE DOMAIN positive_quantity AS integer CHECK (VALUE > 0)` | Reusable constraints on values |

## Upserts and change handling

```sql
BEGIN;
INSERT INTO products (sku, name, price, stock)
VALUES ('KB', 'Keyboard', 55, 10)
ON CONFLICT (sku) DO UPDATE SET price = EXCLUDED.price
RETURNING sku, price;
ROLLBACK;
```

The unique constraint on SKU identifies a conflict. `EXCLUDED` exposes the proposed insert row. PostgreSQL 15 and newer also support `MERGE` for conditional changes driven by matching a source with a target. Use an explicit conflict target for a key-based upsert.

## Views, functions, procedures, and triggers

A view stores a query definition. A materialized view stores results that must be refreshed. A function returns a value or set and can participate in a query. A procedure is called with `CALL` and can control a transaction only in eligible invocation contexts. Triggers execute automatically for designated events. Choose a declarative constraint when it can express the rule directly.

```sql
CREATE OR REPLACE FUNCTION postgres_study.order_total(target_order_id integer)
RETURNS numeric
LANGUAGE sql
STABLE
AS $$
    SELECT COALESCE(SUM(quantity * unit_price), 0)
    FROM postgres_study.order_items
    WHERE order_id = target_order_id;
$$;

SELECT postgres_study.order_total(1);
```

Expect 100. `STABLE` is appropriate here because the read-only function sees the calling query's snapshot. PL/pgSQL adds local variables, conditions, loops, and exception blocks for multi-step routines. See the [SQL language reference](https://www.postgresql.org/docs/current/sql.html) and [PL/pgSQL guide](https://www.postgresql.org/docs/current/plpgsql.html).
