-- Knowledge Base Mock Data Migration
-- Usage: mysql -u root -p knowledge_base < database/mock_data.sql

DELETE FROM messages;
DELETE FROM conversations;
DELETE FROM documents;
DELETE FROM users;

INSERT INTO users (id, email, password_hash, name, created_at) VALUES
('550e8400-e29b-41d4-a716-446655440000', 'test1@qq.com', '$2a$10$/UF1DfTV1ZPyEpCD5g3ND.SdrLxA9X3I7AbGqqrMvdF7t9IqM3d0C', 'test1', '2024-01-01 10:00:00'),
('1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d', 'user@example.com', '$2a$10$N9qo8uLOickgx2ZMRZoMye.IjzqAKL9xL5jvMFVdNJHvGCgTq/VEq', 'Test User', '2024-01-02 14:30:00');

INSERT INTO documents (id, user_id, name, type, size, path, content, created_at) VALUES
('2a3b4c5d-6e7f-8a9b-0c1d-2e3f4a5b6c7d', '550e8400-e29b-41d4-a716-446655440000', 'AI-Technology-Whitepaper.pdf', 'pdf', 2350000, '/uploads/ai-whitepaper.pdf', 'Artificial Intelligence (AI) is a branch of computer science that aims to create intelligent machines.', '2024-01-15 09:00:00'),
('3a4b5c6d-7e8f-9a0b-1c2d-3e4f5a6b7c8d', '550e8400-e29b-41d4-a716-446655440000', 'Machine-Learning-Notes.md', 'markdown', 45000, '/uploads/ml-notes.md', '# Introduction to Machine Learning\n\nMachine learning is a subset of artificial intelligence that enables systems to learn from data.', '2024-01-14 11:30:00'),
('4a5b6c7d-8e9f-0a1b-2c3d-4e5f6a7b8c9d', '550e8400-e29b-41d4-a716-446655440000', 'Deep-Learning-Survey.docx', 'docx', 1100000, '/uploads/deep-learning-review.docx', 'Deep learning is a subset of machine learning using neural networks with multiple layers.', '2024-01-13 16:45:00'),
('5a6b7c8d-9e0f-1a2b-3c4d-5e6f7a8b9c0d', '550e8400-e29b-41d4-a716-446655440000', 'Python-Tutorial.txt', 'txt', 23000, '/uploads/python-tutorial.txt', 'Python is a high-level programming language known for its simplicity and readability.', '2024-01-12 10:20:00'),
('6a7b8c9d-0e1f-2a3b-4c5d-6e7f8a9b0c1d', '1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d', 'Data-Analysis-Guide.pdf', 'pdf', 1560000, '/uploads/data-analysis-guide.pdf', 'Data analysis is the process of inspecting, cleansing, transforming, and modeling data.', '2024-01-16 08:00:00');

INSERT INTO conversations (id, user_id, title, model_name, created_at) VALUES
('7a8b9c0d-1e2f-3a4b-5c6d-7e8f9a0b1c2d', '550e8400-e29b-41d4-a716-446655440000', 'AI Technology Discussion', 'qwen3.5-122b-a10b', '2024-01-15 14:00:00'),
('8a9b0c1d-2e3f-4a5b-6c7d-8e9f0a1b2c3d', '550e8400-e29b-41d4-a716-446655440000', 'Machine Learning Notes', 'qwen3-72b-chat', '2024-01-14 10:30:00');

INSERT INTO messages (id, conversation_id, role, content, citations, created_at) VALUES
('9a0b1c2d-3e4f-5a6b-7c8d-9e0f1a2b3c4d', '7a8b9c0d-1e2f-3a4b-5c6d-7e8f9a0b1c2d', 'user', 'What is artificial intelligence?', '', '2024-01-15 14:00:00'),
('0b1c2d3e-4f5a-6b7c-8d9e-0f1a2b3c4d5e', '7a8b9c0d-1e2f-3a4b-5c6d-7e8f9a0b1c2d', 'assistant', 'AI is a branch of computer science that aims to create intelligent machines.', 'AI-Technology-Whitepaper.pdf', '2024-01-15 14:01:00'),
('1c2d3e4f-5a6b-7c8d-9e0f-1a2b3c4d5e6f', '7a8b9c0d-1e2f-3a4b-5c6d-7e8f9a0b1c2d', 'user', 'What is the difference between ML and DL?', '', '2024-01-15 14:05:00'),
('2d3e4f5a-6b7c-8d9e-0f1a-2b3c4d5e6f7a', '7a8b9c0d-1e2f-3a4b-5c6d-7e8f9a0b1c2d', 'assistant', 'Machine learning is a subset of AI, while deep learning is a subset of ML.', 'Machine-Learning-Notes.md', '2024-01-15 14:06:00');

SELECT 'Mock data inserted successfully!' as message;
