-- +goose Up
-- Seed user: test@example.com / password123
-- bcrypt hash of "password123" with cost 12
INSERT INTO users (id, name, email, password) VALUES
    ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Test User', 'test@example.com', '$2a$12$5/cUY9stcJQQkQZjVxNa1ey6cGDEogEYouRQS7B5Qtx4BMwJLawSa');

INSERT INTO projects (id, name, description, owner_id) VALUES
    ('b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Demo Project', 'A sample project for testing', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11');

INSERT INTO tasks (id, title, description, status, priority, project_id, assignee_id, created_by) VALUES
    ('c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Set up CI/CD', 'Configure GitHub Actions pipeline', 'todo', 'high', 'b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11'),
    ('c1eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Write API docs', 'Document all REST endpoints', 'in_progress', 'medium', 'b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11'),
    ('c2eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Deploy to staging', 'Push the app to staging environment', 'done', 'low', 'b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', NULL, 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11');

-- +goose Down
DELETE FROM tasks WHERE id IN ('c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c1eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'c2eebc99-9c0b-4ef8-bb6d-6bb9bd380a11');
DELETE FROM projects WHERE id = 'b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11';
DELETE FROM users WHERE id = 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11';
