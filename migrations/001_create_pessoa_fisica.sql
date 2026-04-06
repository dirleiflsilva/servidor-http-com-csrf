CREATE TABLE IF NOT EXISTS pessoa_fisica (
    id BIGSERIAL PRIMARY KEY,
    renda_mensal NUMERIC(15,2) NOT NULL,
    idade INTEGER NOT NULL CHECK (idade >= 0),
    nome_completo VARCHAR(255) NOT NULL,
    celular VARCHAR(20) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    categoria VARCHAR(50) NOT NULL,
    saldo NUMERIC(15,2) NOT NULL DEFAULT 0 CHECK (saldo >= 0)
);
