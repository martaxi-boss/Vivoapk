-- An administrator's permission to link an account at the next sign-in
-- through the identity provider names the person by the email the
-- provider vouches for, no longer by the account's name. A permission
-- given before ends, to be given again with the person's email. One
-- email waits for one account at most, regardless of the case of its
-- ASCII letters: the C collation folds no other letter onto them.
ALTER TABLE users
    ADD COLUMN provider_link_email text CHECK (octet_length(provider_link_email) BETWEEN 1 AND 254);
ALTER TABLE users DROP COLUMN provider_link_allowed;
CREATE UNIQUE INDEX users_provider_link_email_idx ON users (lower(provider_link_email COLLATE "C")) WHERE provider_link_email IS NOT NULL;
