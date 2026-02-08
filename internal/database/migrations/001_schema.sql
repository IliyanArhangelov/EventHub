-- 1. Users Table (Потребители)
CREATE TABLE IF NOT EXISTS users (
                                     id BIGSERIAL PRIMARY KEY,
                                     email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL CHECK (role IN ('admin', 'organizer', 'user')),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );

-- 2. Locations Table (Локации)
CREATE TABLE IF NOT EXISTS locations (
                                         id BIGSERIAL PRIMARY KEY,
                                         name VARCHAR(255) NOT NULL,
    address TEXT NOT NULL,
    capacity INT NOT NULL,
    coordinates VARCHAR(100) -- Пример: "42.6977,23.3219"
    );

-- 3. Events Table (Събития)
-- 3. Events Table (Събития)
CREATE TABLE IF NOT EXISTS events (
                                      id BIGSERIAL PRIMARY KEY,
                                      organizer_id BIGINT NOT NULL REFERENCES users(id),
    location_id BIGINT NOT NULL REFERENCES locations(id),
    title VARCHAR(255) NOT NULL,
    description TEXT,

    image_url VARCHAR(255), -- <--- ТОВА Е НОВИЯТ РЕД

    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'cancelled', 'completed')),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );

-- 4. Ticket Types (Видове билети за събитие)
CREATE TABLE IF NOT EXISTS ticket_types (
                                            id BIGSERIAL PRIMARY KEY,
                                            event_id BIGINT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL, -- "VIP", "Regular"
    price DECIMAL(10, 2) NOT NULL,
    quantity INT NOT NULL, -- Обща бройка пуснати билети от този тип
    sold_quantity INT DEFAULT 0
    );

-- 5. Bookings (Резервации)
CREATE TABLE IF NOT EXISTS bookings (
                                        id BIGSERIAL PRIMARY KEY,
                                        user_id BIGINT NOT NULL REFERENCES users(id),
    event_id BIGINT NOT NULL REFERENCES events(id),
    status VARCHAR(50) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed', 'cancelled')),
    total_price DECIMAL(10, 2) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );

-- 6. Booking Items (Кой билет точно е купен)
CREATE TABLE IF NOT EXISTS booking_items (
                                             id BIGSERIAL PRIMARY KEY,
                                             booking_id BIGINT NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
    ticket_type_id BIGINT NOT NULL REFERENCES ticket_types(id),
    quantity INT NOT NULL
    );

-- 7. Event Reviews (Ревюта за събития)
CREATE TABLE IF NOT EXISTS event_reviews (
                                             id BIGSERIAL PRIMARY KEY,
                                             user_id BIGINT NOT NULL REFERENCES users(id),
    event_id BIGINT NOT NULL REFERENCES events(id),
    rating INT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT unique_user_event_review UNIQUE (user_id, event_id)
    );

-- 8. Organizer Reviews (НОВО: Ревюта за организатори)
CREATE TABLE IF NOT EXISTS organizer_reviews (
                                                 id BIGSERIAL PRIMARY KEY,
                                                 reviewer_id BIGINT NOT NULL REFERENCES users(id), -- Кой пише ревюто
    organizer_id BIGINT NOT NULL REFERENCES users(id), -- За кого е ревюто
    rating INT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT unique_user_organizer_review UNIQUE (reviewer_id, organizer_id) -- Само 1 ревю на организатор
    );

-- 9. Notifications (Известия)
CREATE TABLE IF NOT EXISTS notifications (
                                             id BIGSERIAL PRIMARY KEY,
                                             user_id BIGINT NOT NULL REFERENCES users(id),
    message TEXT NOT NULL,
    is_read BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );