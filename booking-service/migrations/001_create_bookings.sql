-- Booking Service: one service = one schema (tenant-isolated bookings only)
-- Lifecycle: CREATED → CONFIRMED → COMPLETED; CREATED/CONFIRMED → CANCELLED
-- Types: TIME, TOKEN, SEAT (from Catalog; queue/availability handled elsewhere)
-- Run: .\run-booking-migration.ps1   (creates if missing; safe to rerun)
-- Replace (drop+recreate): .\replace-booking-migration.ps1

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE SCHEMA IF NOT EXISTS booking;

CREATE TABLE IF NOT EXISTS booking.bookings (
  id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  tenant_id    UUID NOT NULL,
  user_id      UUID NOT NULL,
  service_id   UUID NOT NULL,

  booking_type VARCHAR(20) NOT NULL CHECK (booking_type IN ('TIME', 'TOKEN', 'SEAT')),

  booking_date DATE,
  start_time   TIME,
  end_time     TIME,

  quantity     INT NOT NULL DEFAULT 1 CHECK (quantity >= 1),
  status       VARCHAR(20) NOT NULL CHECK (status IN ('CREATED', 'CONFIRMED', 'CANCELLED', 'COMPLETED')),

  created_at   TIMESTAMP NOT NULL DEFAULT now(),
  updated_at   TIMESTAMP NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_bookings_tenant_id ON booking.bookings(tenant_id);
CREATE INDEX IF NOT EXISTS idx_bookings_user_id ON booking.bookings(tenant_id, user_id);
CREATE INDEX IF NOT EXISTS idx_bookings_service_id ON booking.bookings(tenant_id, service_id);
CREATE INDEX IF NOT EXISTS idx_bookings_status ON booking.bookings(tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_bookings_booking_date ON booking.bookings(tenant_id, booking_date);
