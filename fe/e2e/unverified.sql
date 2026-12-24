-- Bob is Unverified, and signed up just now so the 7-day cleanup keeps him.
-- The password is "password". The hash uses cheap argon2id parameters (m=8192,t=1,p=1).
INSERT INTO travelers (email, password_hash, guide_language, created_at) VALUES (
    'bob@example.com',
    '$argon2id$v=19$m=8192,t=1,p=1$c2FsdHNhbHRzYWx0c2FsdA$gr2igq8kIMaGG2q4HuAOXTQvjon0oR+6cq80E334fGQ',
    'en',
    strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
);
