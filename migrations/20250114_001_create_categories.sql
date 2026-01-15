-- Create categories table
CREATE TABLE IF NOT EXISTS categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    slug VARCHAR(100) NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Insert default categories from CSV data
INSERT INTO categories (name, slug) VALUES 
    ('Museum', 'museum'),
    ('Pantai', 'pantai'),
    ('Wisata Sejarah & Budaya', 'wisata-sejarah-budaya'),
    ('Taman', 'taman'),
    ('Wisata Alam', 'wisata-alam'),
    ('Kuliner', 'kuliner'),
    ('Candi', 'candi'),
    ('Goa', 'goa')
ON CONFLICT (slug) DO NOTHING;
