ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS probe_rate_markup numeric(10,4)
    CHECK (probe_rate_markup >= 0);

COMMENT ON COLUMN groups.probe_rate_markup IS
    'Fixed markup over the highest probed upstream base rate. NULL disables automatic group pricing.';
