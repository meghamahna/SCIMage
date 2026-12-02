-- Audit reads filter by tenant and walk newest first (ORDER BY at DESC, id DESC
-- LIMIT n). With only separate tenant_id and at indexes, Postgres must pick one
-- and filter or sort the rest; this one serves both the filter and the order,
-- so a busy tenant's window reads its newest rows directly. The (at) index still
-- serves reviews across every tenant.
CREATE INDEX idx_audit_log_tenant_at ON audit_log (tenant_id, at DESC, id DESC);
