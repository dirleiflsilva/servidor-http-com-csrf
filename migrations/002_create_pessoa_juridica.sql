CREATE TABLE IF NOT EXISTS pessoa_juridica (
    id BIGSERIAL PRIMARY KEY,
    faturamento NUMERIC(15,2) NOT NULL,
    idade INTEGER NOT NULL CHECK (idade >= 0),
    nome_fantasia VARCHAR(255) NOT NULL,
    celular VARCHAR(20) NOT NULL,
    email_corporativo VARCHAR(255) NOT NULL UNIQUE,
    categoria VARCHAR(50) NOT NULL,
    saldo NUMERIC(15,2) NOT NULL DEFAULT 0 CHECK (saldo >= 0)
);
