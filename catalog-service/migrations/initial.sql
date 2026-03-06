CREATE TABLE IF NOT EXISTS provider (
      id uuid PRIMARY KEY,
      name VARCHAR(100) NOT NULL
);

CREATE TABLE IF NOT EXISTS offering (
    id uuid PRIMARY KEY,
    provider_id uuid NOT NULL,
    name VARCHAR NOT NULL,
    price NUMERIC(12,2) NOT NULL,
    CONSTRAINT provider
        FOREIGN KEY (provider_id) REFERENCES provider(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS template (
    id uuid PRIMARY KEY,
    offering_id uuid NOT NULL,
    code VARCHAR NOT NULL,
    name VARCHAR NOT NULL,
    UNIQUE (offering_id, code),
    CONSTRAINT offering
        FOREIGN KEY (offering_id) REFERENCES offering(id) ON DELETE CASCADE
);
