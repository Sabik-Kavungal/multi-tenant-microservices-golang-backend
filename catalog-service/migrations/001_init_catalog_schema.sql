-- Catalog Service: simple schema (categories + services only)
-- Multi-tenant: all tables have tenant_id; all queries MUST filter by tenant_id

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Drop legacy tables if present (order respects FKs)
DROP TABLE IF EXISTS availability_rules;
DROP TABLE IF EXISTS pricing_rules;
DROP TABLE IF EXISTS offering_resources;
DROP TABLE IF EXISTS variants;
DROP TABLE IF EXISTS resources;
DROP TABLE IF EXISTS offerings;
DROP TABLE IF EXISTS categories;

-- Categories
CREATE TABLE categories (
  id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  tenant_id  UUID NOT NULL,
  name       VARCHAR(100) NOT NULL,
  is_active  BOOLEAN NOT NULL DEFAULT true,
  created_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE INDEX idx_categories_tenant_id ON categories(tenant_id);
CREATE INDEX idx_categories_is_active ON categories(tenant_id, is_active);

-- Services (main bookable item)
CREATE TABLE services (
  id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  tenant_id         UUID NOT NULL,
  category_id       UUID NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
  name              VARCHAR(150) NOT NULL,
  description       TEXT,
  booking_type      VARCHAR(20) NOT NULL CHECK (booking_type IN ('TIME', 'TOKEN', 'SEAT')),
  duration_minutes  INT,
  capacity          INT,
  price             NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (price >= 0),
  is_active         BOOLEAN NOT NULL DEFAULT true,
  created_at        TIMESTAMP NOT NULL DEFAULT now()
);

CREATE INDEX idx_services_tenant_id ON services(tenant_id);
CREATE INDEX idx_services_category_id ON services(category_id);
CREATE INDEX idx_services_is_active ON services(tenant_id, is_active);
