CREATE TABLE IF NOT EXISTS movies (
                                      id SERIAL PRIMARY KEY,
                                      title VARCHAR(255) NOT NULL UNIQUE,
    year INTEGER NOT NULL,
    rating FLOAT NOT NULL,
    genre VARCHAR(100) NOT NULL,
    director VARCHAR(255) NOT NULL,
    actors JSONB NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );

-- Insert sample data
INSERT INTO movies (title, year, rating, genre, director, actors, description) VALUES
                                                                                   ('Inception', 2010, 8.8, 'Sci-Fi', 'Christopher Nolan', '["Leonardo DiCaprio", "Joseph Gordon-Levitt", "Elliot Page"]', 'A thief who steals corporate secrets through dream-sharing technology is given the task of planting an idea into the mind of a CEO.'),
                                                                                   ('The Dark Knight', 2008, 9.0, 'Action', 'Christopher Nolan', '["Christian Bale", "Heath Ledger", "Aaron Eckhart"]', 'When the menace known as the Joker wreaks havoc and chaos on the people of Gotham, Batman must accept one of the greatest psychological and physical tests of his ability to fight injustice.'),
                                                                                   ('Pulp Fiction', 1994, 8.9, 'Crime', 'Quentin Tarantino', '["John Travolta", "Uma Thurman", "Samuel L. Jackson"]', 'The lives of two mob hitmen, a boxer, a gangster and his wife intertwine in four tales of violence and redemption.')
    ON CONFLICT (title) DO NOTHING;