CREATE TABLE IF NOT EXISTS provider (
      id uuid PRIMARY KEY,
      name VARCHAR(100) NOT NULL
);

CREATE TABLE IF NOT EXISTS offering (
    id uuid PRIMARY KEY,
    providerId uuid NOT NULL,
    name VARCHAR NOT NULL,
    price REAL NULL,
    CONSTRAINT provider
        FOREIGN KEY (providerId) REFERENCES provider(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS template (
    id uuid PRIMARY KEY,
    offeringId uuid NULL,
    code VARCHAR NOT NULL,
    name VARCHAR NOT NULL,
    UNIQUE (offeringId, code),
    CONSTRAINT offering
        FOREIGN KEY (offeringId) REFERENCES offering(id) ON DELETE CASCADE
);