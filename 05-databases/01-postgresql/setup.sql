BEGIN;

CREATE SCHEMA postgres_study;
SET LOCAL search_path TO postgres_study, public;

CREATE TABLE customers (
    id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email text NOT NULL UNIQUE,
    name text NOT NULL
);

CREATE TABLE products (
    id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    sku text NOT NULL UNIQUE,
    name text NOT NULL,
    price numeric(10, 2) NOT NULL CHECK (price >= 0),
    stock integer NOT NULL CHECK (stock >= 0),
    attributes jsonb NOT NULL DEFAULT '{}'
);

CREATE TABLE orders (
    id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    customer_id integer NOT NULL REFERENCES customers(id),
    status text NOT NULL CHECK (status IN ('pending', 'paid', 'cancelled')),
    placed_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE order_items (
    order_id integer REFERENCES orders(id) ON DELETE CASCADE,
    product_id integer REFERENCES products(id),
    quantity integer NOT NULL CHECK (quantity > 0),
    unit_price numeric(10, 2) NOT NULL CHECK (unit_price >= 0),
    PRIMARY KEY (order_id, product_id)
);

INSERT INTO customers (email, name) VALUES
    ('asha@example.com', 'Asha'),
    ('dev@example.com', 'Dev'),
    ('mira@example.com', 'Mira');

INSERT INTO products (sku, name, price, stock, attributes) VALUES
    ('KB', 'Keyboard', 50, 10, '{"category":"accessories","wireless":false}'),
    ('MS', 'Mouse', 25, 20, '{"category":"accessories","wireless":true}'),
    ('MN', 'Monitor', 200, 5, '{"category":"displays","size":27}');

INSERT INTO orders (customer_id, status, placed_at) VALUES
    (1, 'paid', '2025-01-02 09:00+00'),
    (2, 'paid', '2025-01-03 09:00+00'),
    (1, 'pending', '2025-02-02 09:00+00'),
    (1, 'paid', '2025-02-03 09:00+00'),
    (2, 'cancelled', '2025-02-04 09:00+00');

INSERT INTO order_items (order_id, product_id, quantity, unit_price) VALUES
    (1, 1, 1, 50), (1, 2, 2, 25), (2, 3, 1, 200),
    (3, 2, 1, 25), (4, 1, 2, 50), (5, 3, 1, 200);

COMMIT;
