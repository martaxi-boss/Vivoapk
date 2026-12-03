-- The bytes the whole server received from sources, by UTC day, while the
-- playback history is kept, and for as many days: what the source cache
-- and the relays read from the sources, reads the cache answered left out.
CREATE TABLE received_days (
    day date PRIMARY KEY,
    bytes bigint NOT NULL CHECK (bytes >= 0)
);
