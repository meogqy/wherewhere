-- wherewhere initial schema (reference; GORM AutoMigrate used in dev)

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- PostGIS optional for MVP; enable when geofence worker lands:
-- CREATE EXTENSION IF NOT EXISTS postgis;
