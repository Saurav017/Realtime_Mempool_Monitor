CREATE TABLE IF NOT EXISTS transactions (
    id SERIAL PRIMARY KEY,
    hash TEXT UNIQUE,
    from_address TEXT,
    to_address TEXT,
    gas_price TEXT,
    time TIMESTAMP DEFAULT NOW()
);
