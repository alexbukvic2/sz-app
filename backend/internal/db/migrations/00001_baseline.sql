-- Baseline: an empty starting point so the migration mechanism is exercised
-- before the first domain table exists.

-- +goose Up
SELECT 1;

-- +goose Down
SELECT 1;
