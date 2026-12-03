-- The identity provider's issuer and endpoints are https:// addresses,
-- or http:// ones on this machine, unless provider_allow_http accepts
-- http:// anywhere. A server whose issuer is an http:// address elsewhere
-- keeps signing in: the setting is turned on for it.
ALTER TABLE settings
    ADD COLUMN provider_allow_http boolean NOT NULL DEFAULT false;
UPDATE settings SET provider_allow_http = true
    WHERE provider_issuer ~* '^http://'
        AND provider_issuer !~* '^http://(localhost|127(\.[0-9]{1,3}){3}|\[::1\])(:[0-9]*)?(/|$)';
