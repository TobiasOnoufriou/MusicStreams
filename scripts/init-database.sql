CREATE TABLE users (
    id uuid primary key default gen_random_uuid(),
    email varchar(512),
    username varchar(512),
    auth_sub varchar(512),
    
    CONSTRAINT unique_email UNIQUE (email),
    CONSTRAINT unique_username UNIQUE(username)
);

CREATE TABLE music_directory (
    music_id uuid primary key default gen_random_uuid(),
    user_id uuid unique not null,
    music_reference varchar(255) not null,

    CONSTRAINT fk_music_directory_user
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE RESTRICT
        ON UPDATE CASCADE    
);