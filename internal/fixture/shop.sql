-- Generate the entire dataset inside PostgreSQL. Fixed timestamps and integer
-- arithmetic keep the same logical rows across runs, locales and time zones.
CREATE SCHEMA shop;

CREATE TABLE shop.customers (
    id integer PRIMARY KEY,
    email text NOT NULL UNIQUE
);
CREATE TABLE shop.products (
    id integer PRIMARY KEY,
    sku text NOT NULL UNIQUE,
    price_cents integer NOT NULL CHECK (price_cents > 0)
);
CREATE TABLE shop.inventory (
    product_id integer PRIMARY KEY REFERENCES shop.products (id),
    on_hand integer NOT NULL CHECK (on_hand >= 0)
);
CREATE TABLE shop.orders (
    id integer PRIMARY KEY,
    customer_id integer NOT NULL,
    placed_at timestamptz NOT NULL,
    total_cents integer NOT NULL CHECK (total_cents > 0)
);
CREATE TABLE shop.order_items (
    order_id integer NOT NULL,
    line_no integer NOT NULL,
    product_id integer NOT NULL,
    quantity integer NOT NULL CHECK (quantity > 0),
    unit_price_cents integer NOT NULL CHECK (unit_price_cents > 0),
    PRIMARY KEY (order_id, line_no)
);
CREATE TABLE shop.payments (
    order_id integer PRIMARY KEY,
    captured_at timestamptz NOT NULL,
    amount_cents integer NOT NULL CHECK (amount_cents > 0)
);

INSERT INTO shop.customers
SELECT n, 'customer-' || n || '@example.invalid'
FROM generate_series(1, {{customers}}) AS customer(n);

INSERT INTO shop.products
SELECT n, 'SKU-' || n, 199 + (271 * n) % 50000
FROM generate_series(1, {{products}}) AS product(n);

INSERT INTO shop.inventory
SELECT id, (id * 59) % 1000 FROM shop.products;

INSERT INTO shop.order_items
SELECT o.id, l.n, p.id, 1 + (o.id + l.n) % 4, p.price_cents
FROM generate_series(1, {{orders}}) AS o(id)
CROSS JOIN (VALUES (1), (2), (3)) AS l(n)
JOIN shop.products p ON p.id = 1 + (o.id + l.n - 2) % {{products}}
WHERE l.n <= 1 + (o.id - 1) % 3;

INSERT INTO shop.orders
SELECT order_id, 1 + (order_id - 1) % {{customers}},
       timestamptz '2024-01-01 00:00:00+00' + order_id * interval '30 seconds',
       sum(quantity * unit_price_cents)
FROM shop.order_items
GROUP BY order_id;

INSERT INTO shop.payments
SELECT id, placed_at + interval '12 seconds', total_cents FROM shop.orders;

-- Bulk validation avoids queuing millions of row-level constraint triggers.
ALTER TABLE shop.orders ADD CONSTRAINT orders_customer_fk
    FOREIGN KEY (customer_id) REFERENCES shop.customers (id);
ALTER TABLE shop.order_items ADD FOREIGN KEY (order_id) REFERENCES shop.orders (id);
ALTER TABLE shop.order_items ADD FOREIGN KEY (product_id) REFERENCES shop.products (id);
ALTER TABLE shop.payments ADD FOREIGN KEY (order_id) REFERENCES shop.orders (id);
