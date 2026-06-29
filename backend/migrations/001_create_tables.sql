CREATE TABLE IF NOT EXISTS packages (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    destination VARCHAR(255) NOT NULL,
    country VARCHAR(100) NOT NULL,
    region VARCHAR(100) NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    price_eur DECIMAL(10,2) NOT NULL,
    duration_days INTEGER NOT NULL,
    departure_city VARCHAR(100) NOT NULL,
    hotel_name VARCHAR(255) NOT NULL DEFAULT '',
    hotel_stars INTEGER NOT NULL DEFAULT 3,
    meal_plan VARCHAR(50) NOT NULL DEFAULT 'half-board',
    activities JSONB NOT NULL DEFAULT '[]',
    tags JSONB NOT NULL DEFAULT '[]',
    flight_direct BOOLEAN NOT NULL DEFAULT false,
    available_from DATE NOT NULL DEFAULT CURRENT_DATE,
    available_to DATE NOT NULL DEFAULT (CURRENT_DATE + INTERVAL '1 year'),
    image_url VARCHAR(500) NOT NULL DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_packages_country ON packages(country);
CREATE INDEX IF NOT EXISTS idx_packages_price ON packages(price_eur);
CREATE INDEX IF NOT EXISTS idx_packages_departure ON packages(departure_city);
CREATE INDEX IF NOT EXISTS idx_packages_destination ON packages(destination);
