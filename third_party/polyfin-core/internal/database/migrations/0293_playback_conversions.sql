-- Whether a converted playback converted its video, and whether it
-- converted its audio, NULL for a playback that was not converted and for
-- those kept before Polyfin told them apart.
ALTER TABLE playback_history
    ADD COLUMN video_converted boolean,
    ADD COLUMN audio_converted boolean,
    ADD CONSTRAINT playback_history_converted CHECK (method = 'conversion' OR video_converted IS NULL AND audio_converted IS NULL);
