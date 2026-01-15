-- Create place_images table for multiple images per place
CREATE TABLE IF NOT EXISTS place_images (
    id SERIAL PRIMARY KEY,
    place_id INTEGER NOT NULL REFERENCES places(id) ON DELETE CASCADE,
    image_url TEXT NOT NULL,
    is_primary BOOLEAN DEFAULT false,
    sort_order INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create index for place_id lookup
CREATE INDEX IF NOT EXISTS idx_place_images_place_id ON place_images (place_id);

-- Create index for primary image lookup
CREATE INDEX IF NOT EXISTS idx_place_images_primary ON place_images (place_id, is_primary);
