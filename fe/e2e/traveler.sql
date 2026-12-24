-- Ana is Verified. The password is "password". The hash uses cheap argon2id parameters (m=8192,t=1,p=1).
INSERT INTO travelers (email, password_hash, guide_language, created_at, verified_at) VALUES (
    'ana@example.com',
    '$argon2id$v=19$m=8192,t=1,p=1$c2FsdHNhbHRzYWx0c2FsdA$gr2igq8kIMaGG2q4HuAOXTQvjon0oR+6cq80E334fGQ',
    'en',
    '2026-12-01T00:00:00Z',
    '2026-12-01T00:00:00Z'
);
