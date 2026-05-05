CREATE TYPE user_role AS ENUM ('admin', 'user');
CREATE TYPE booking_status AS ENUM ('active', 'cancelled');

CREATE TABLE users (
                       id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                       email TEXT NOT NULL UNIQUE,
                       password_hash TEXT,
                       role user_role NOT NULL,
                       created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE INDEX idx_users_email ON users(email);

CREATE TABLE rooms (
                       id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                       name TEXT NOT NULL,
                       description TEXT,
                       capacity INT,
                       created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE TABLE schedules (
                           id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                           room_id UUID NOT NULL UNIQUE REFERENCES rooms(id) ON DELETE CASCADE,
                           start_time TIME NOT NULL,
                           end_time TIME NOT NULL,
                           days_of_week INT[] NOT NULL,

                           CHECK (array_length(days_of_week, 1) > 0)
);

CREATE INDEX idx_schedules_room_id ON schedules(room_id);

CREATE TABLE slots (
                       id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                       room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
                       start_time TIMESTAMP WITH TIME ZONE NOT NULL,
                       end_time TIMESTAMP WITH TIME ZONE NOT NULL,

                       UNIQUE (room_id, start_time)
);

CREATE INDEX idx_slots_room_date
    ON slots (room_id, start_time);

CREATE INDEX idx_slots_time_range
    ON slots (start_time, end_time);

CREATE TABLE bookings (
                          id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                          user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                          slot_id UUID NOT NULL REFERENCES slots(id) ON DELETE CASCADE,
                          status booking_status NOT NULL DEFAULT 'active',
                          conference_link TEXT,
                          created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE INDEX idx_bookings_user_id ON bookings(user_id);
CREATE INDEX idx_bookings_slot_id ON bookings(slot_id);
CREATE INDEX idx_bookings_status ON bookings(status);
CREATE INDEX idx_bookings_active_slot ON bookings(slot_id) WHERE status = 'active';