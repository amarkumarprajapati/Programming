# Setup and SQL fundamentals

Install [PostgreSQL for Windows](https://www.postgresql.org/download/windows/) with the server and command-line tools, or connect to an existing development server. `psql` is the terminal client. If PowerShell cannot find it, add the PostgreSQL installation's `bin` directory to your PATH or invoke `psql.exe` with its full path. Follow the [practice database setup](README.md#start-here), then use `\conninfo` to confirm the connection, `\dt postgres_study.*` to list tables, and `\d postgres_study.orders` to inspect columns and constraints.

## How PostgreSQL organizes data

A server instance manages a database cluster containing databases. Within a database, schemas group named objects such as tables, functions, and views. Connections select one database. `search_path` determines which schemas PostgreSQL searches for unqualified names, so use qualified names when the intended schema matters.

Each row represents one record at the table's chosen level of detail. In the practice database, a customer can place many orders, and a product can appear in many orders. The `order_items` junction table models that many-to-many relationship. Its composite primary key permits one row per product in each order. Its `unit_price` stores the price at purchase time, so changing the product's current price leaves historical totals accurate.

| Concept | What it controls |
| --- | --- |
| Primary key | Unique, non-null identity for each row |
| Foreign key | Whether a reference has a matching row in another table |
| Unique constraint | Duplicate values or combinations, with separate nulls allowed by default |
| Check constraint | Rules evaluated on a row. Add `NOT NULL` if an unknown result should also fail |
| Default | Value supplied when an insert omits the column or uses the `DEFAULT` keyword |
| Identity column | A sequence-generated value. Gaps can occur after rollbacks or conflicts |

Use `numeric` for exact decimal calculations, `text` for unconstrained strings, `boolean` for flags, `date` for calendar dates, and `timestamptz` for instants. PostgreSQL displays `timestamptz` values using the session time zone. Store a separate zone identifier if the original local zone has business meaning.

## Read and change data

```sql
SELECT sku, name, price
FROM products
WHERE price BETWEEN 25 AND 100
ORDER BY price DESC, sku
LIMIT 5;

BEGIN;
INSERT INTO products (sku, name, price, stock)
VALUES ('PD', 'Mouse pad', 10, 25)
RETURNING id, sku;

UPDATE products SET stock = stock + 5 WHERE sku = 'PD'
RETURNING stock;

DELETE FROM products WHERE sku = 'PD' RETURNING sku;
ROLLBACK;
```

`RETURNING` returns affected rows directly. `BETWEEN` includes both boundaries. Use a unique tie-breaker in `ORDER BY` for deterministic pagination. `NULL` signifies a missing or unknown value. Use `IS NULL` to test for it, `COALESCE` for a fallback, and `IS DISTINCT FROM` for an inequality comparison that treats null as a comparable value. `WHERE` keeps only rows where its condition is true.

## Join and summarize

```sql
SELECT c.name, COUNT(o.id) AS paid_orders
FROM customers AS c
LEFT JOIN orders AS o
  ON o.customer_id = c.id AND o.status = 'paid'
GROUP BY c.id, c.name
ORDER BY paid_orders DESC, c.id;
```

Expect Asha with 2, Dev with 1, and Mira with 0. The filter belongs in the join condition so unmatched customers remain visible. `COUNT(o.id)` skips the null placeholder for Mira. `COUNT(*)` would count it. `WHERE` filters rows before grouping, and `HAVING` filters groups after aggregation. Use an inner join for matching pairs, a full outer join to retain unmatched rows from both sides, or a cross join for every combination.

Continue with the [SQL language reference](https://www.postgresql.org/docs/current/sql.html).
