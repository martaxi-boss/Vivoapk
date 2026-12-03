-- VivoAPK: fence delayed verified logins across commercial revocation.
ALTER TABLE users ADD COLUMN subscription_epoch bigint NOT NULL DEFAULT 0 CHECK (subscription_epoch >= 0);
