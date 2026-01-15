-- Create places table with all fields from CSV
CREATE TABLE IF NOT EXISTS places (
    id SERIAL PRIMARY KEY,
    nama VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL UNIQUE,
    category_id INTEGER REFERENCES categories(id),
    address TEXT,
    maps_embed TEXT,
    description TEXT,
    facilities TEXT,
    ticket_price TEXT,
    opening_hours TEXT,
    route TEXT,
    province VARCHAR(100) DEFAULT 'yogyakarta',
    latitude DOUBLE PRECISION,
    longitude DOUBLE PRECISION,
    is_published BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create index for geolocation queries (for nearby places)
CREATE INDEX IF NOT EXISTS idx_places_coordinates ON places (latitude, longitude);

-- Create index for search queries
CREATE INDEX IF NOT EXISTS idx_places_nama ON places USING gin(to_tsvector('indonesian', nama));
CREATE INDEX IF NOT EXISTS idx_places_description ON places USING gin(to_tsvector('indonesian', description));

-- Create index for category filter
CREATE INDEX IF NOT EXISTS idx_places_category ON places (category_id);

-- Create index for province filter
CREATE INDEX IF NOT EXISTS idx_places_province ON places (province);

-- Create index for slug lookup
CREATE INDEX IF NOT EXISTS idx_places_slug ON places (slug);

-- Create index for published status
CREATE INDEX IF NOT EXISTS idx_places_published ON places (is_published);
