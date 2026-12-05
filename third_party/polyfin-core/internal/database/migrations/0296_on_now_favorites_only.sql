-- Whether On Now lists only the user's favorite channels, falling back to
-- every channel when those air nothing: off for every user, who see their
-- favorite channels first until they turn it on in My account.
ALTER TABLE users ADD COLUMN on_now_favorites_only boolean NOT NULL DEFAULT false;
