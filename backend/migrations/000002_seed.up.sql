-- Seeded dummy users. Password for all three is "password123".
INSERT INTO users (id, email, password_hash, role, full_name) VALUES
    (1, 'staff@aurix.test', '$2a$10$5UjJ07Y5xObBV8m0elYUmuYDu8Aj7eMTFnOdMnjnZM8NGB5uCcY.i', 'staff', 'Aurix Staff'),
    (2, 'alice@aurix.test', '$2a$10$5UjJ07Y5xObBV8m0elYUmuYDu8Aj7eMTFnOdMnjnZM8NGB5uCcY.i', 'customer', 'Alice Customer'),
    (3, 'bob@aurix.test', '$2a$10$5UjJ07Y5xObBV8m0elYUmuYDu8Aj7eMTFnOdMnjnZM8NGB5uCcY.i', 'customer', 'Bob Customer');


INSERT INTO accounts (id, user_id, account_number, currency_code, balance_minor) VALUES
    (1, 2, '1000000001', 'USD', 100000),
    (2, 3, '1000000002', 'USD', 100000);

INSERT INTO beneficiaries (id, owner_user_id, name, account_number) VALUES
    (1, 2, 'Bob Customer', '1000000002'),
    (2, 3, 'Alice Customer', '1000000001');

SELECT setval(pg_get_serial_sequence('users', 'id'), (SELECT MAX(id) FROM users));
SELECT setval(pg_get_serial_sequence('accounts', 'id'), (SELECT MAX(id) FROM accounts));
SELECT setval(pg_get_serial_sequence('beneficiaries', 'id'), (SELECT MAX(id) FROM beneficiaries));

INSERT INTO transfers (
    id, idempotency_key, source_account_id, destination_account_id,
    beneficiary_name, amount_minor, currency_code, reference_number,
    status, review_status, reviewed_by, created_at, updated_at
) VALUES
    ('00000000-0000-0000-0000-000000000001', 'seed-001', 1, 2, 'Bob Customer', 1500, 'USD', 'REF-SEED-1001', 'completed', 'none', NULL, now() - interval '8 days', now() - interval '8 days'),
    ('00000000-0000-0000-0000-000000000002', 'seed-002', 2, 1, 'Alice Customer', 2500, 'USD', 'REF-SEED-1002', 'completed', 'flagged', 1, now() - interval '7 days', now() - interval '7 days'),
    ('00000000-0000-0000-0000-000000000003', 'seed-003', 1, 2, 'Bob Customer', 9999, 'USD', 'REF-SEED-1003', 'completed', 'approved', 1, now() - interval '6 days', now() - interval '6 days'),
    ('00000000-0000-0000-0000-000000000004', 'seed-004', 2, 1, 'Alice Customer', 500, 'USD', 'REF-SEED-1004', 'failed', 'none', NULL, now() - interval '5 days', now() - interval '5 days'),
    ('00000000-0000-0000-0000-000000000005', 'seed-005', 1, 2, 'Bob Customer', 20000, 'USD', 'REF-SEED-1005', 'completed', 'none', NULL, now() - interval '4 days', now() - interval '4 days'),
    ('00000000-0000-0000-0000-000000000006', 'seed-006', 2, 1, 'Alice Customer', 750, 'USD', 'REF-SEED-1006', 'pending', 'none', NULL, now() - interval '3 days', now() - interval '3 days'),
    ('00000000-0000-0000-0000-000000000007', 'seed-007', 1, 2, 'Bob Customer', 3300, 'USD', 'REF-SEED-1007', 'completed', 'flagged', 1, now() - interval '2 days', now() - interval '2 days'),
    ('00000000-0000-0000-0000-000000000008', 'seed-008', 2, 1, 'Alice Customer', 12500, 'USD', 'REF-SEED-1008', 'completed', 'approved', 1, now() - interval '1 day', now() - interval '1 day');
