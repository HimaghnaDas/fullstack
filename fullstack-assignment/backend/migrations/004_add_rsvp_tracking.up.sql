ALTER TABLE guests 
    ADD COLUMN rsvp_date TIMESTAMP DEFAULT NOW(),
    ADD COLUMN plus_ones INTEGER DEFAULT 0,
    ADD COLUMN dietary_restrictions TEXT;

-- Create index for RSVP date queries
CREATE INDEX IF NOT EXISTS idx_guests_rsvp_date ON guests(rsvp_date);
