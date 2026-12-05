-- The administrator who made each API key: a key stands with that
-- account, and goes when it is deleted. The keys made before have no
-- maker, and stand until they are revoked.
ALTER TABLE api_keys ADD COLUMN made_by uuid REFERENCES users(id) ON DELETE CASCADE;
CREATE INDEX api_keys_made_by ON api_keys (made_by) WHERE made_by IS NOT NULL;
