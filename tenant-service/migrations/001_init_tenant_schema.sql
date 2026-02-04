-- Tenant Service Database Schema
-- Multi-tenant SaaS Platform

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Tenants table
CREATE TABLE IF NOT EXISTS tenants (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  name VARCHAR(255) NOT NULL,
  type VARCHAR(50) NOT NULL CHECK (type IN ('CLINIC', 'RESTAURANT', 'SALON', 'OTHER')),
  owner_user_id UUID NOT NULL,
  status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE','SUSPENDED','DELETED')),
  timezone VARCHAR(50) NOT NULL DEFAULT 'UTC',
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  updated_at TIMESTAMP NOT NULL DEFAULT now()
);

-- Indexes for tenants
CREATE INDEX IF NOT EXISTS idx_tenants_owner_user_id ON tenants(owner_user_id);
CREATE INDEX IF NOT EXISTS idx_tenants_status ON tenants(status);
CREATE INDEX IF NOT EXISTS idx_tenants_created_at ON tenants(created_at);

-- Tenant settings table
CREATE TABLE IF NOT EXISTS tenant_settings (
  tenant_id UUID PRIMARY KEY REFERENCES tenants(id) ON DELETE CASCADE,
  max_daily_bookings INT,
  allow_walkins BOOLEAN DEFAULT false,
  cancellation_window_minutes INT DEFAULT 30,
  queue_enabled BOOLEAN DEFAULT true,
  auto_assign_staff BOOLEAN DEFAULT false,
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  updated_at TIMESTAMP NOT NULL DEFAULT now()
);

-- Tenant working hours table
CREATE TABLE IF NOT EXISTS tenant_working_hours (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  day_of_week INT NOT NULL CHECK (day_of_week BETWEEN 0 AND 6),
  open_time TIME,
  close_time TIME,
  is_closed BOOLEAN NOT NULL DEFAULT false,
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  updated_at TIMESTAMP NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, day_of_week)
);

-- Indexes for working hours
CREATE INDEX IF NOT EXISTS idx_working_hours_tenant_id ON tenant_working_hours(tenant_id);
CREATE INDEX IF NOT EXISTS idx_working_hours_day ON tenant_working_hours(day_of_week);

-- Tenant holidays table
CREATE TABLE IF NOT EXISTS tenant_holidays (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
  holiday_date DATE NOT NULL,
  reason TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, holiday_date)
);

-- Indexes for holidays
CREATE INDEX IF NOT EXISTS idx_holidays_tenant_id ON tenant_holidays(tenant_id);
CREATE INDEX IF NOT EXISTS idx_holidays_date ON tenant_holidays(holiday_date);

-- Tenant staff table
CREATE TABLE IF NOT EXISTS tenant_staff (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  tenant_id UUID NOT NULL,
  user_id UUID NOT NULL,
  designation VARCHAR(100) NOT NULL CHECK (designation IN ('ADMIN', 'STAFF')),
  is_active BOOLEAN NOT NULL DEFAULT true,
  joined_at TIMESTAMP NOT NULL DEFAULT now(),
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  updated_at TIMESTAMP NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, user_id)
);

-- Indexes for staff
CREATE INDEX IF NOT EXISTS idx_staff_tenant_id ON tenant_staff(tenant_id);
CREATE INDEX IF NOT EXISTS idx_staff_user_id ON tenant_staff(user_id);
CREATE INDEX IF NOT EXISTS idx_staff_active ON tenant_staff(is_active);

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Triggers for updated_at
CREATE TRIGGER update_tenants_updated_at BEFORE UPDATE ON tenants
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_tenant_settings_updated_at BEFORE UPDATE ON tenant_settings
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_working_hours_updated_at BEFORE UPDATE ON tenant_working_hours
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_tenant_staff_updated_at BEFORE UPDATE ON tenant_staff
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
