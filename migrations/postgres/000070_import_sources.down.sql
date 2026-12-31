-- NOT VALID keeps the jobs already imported from other tools.
ALTER TABLE import_jobs DROP CONSTRAINT IF EXISTS import_jobs_source_check;
ALTER TABLE import_jobs ADD CONSTRAINT import_jobs_source_check CHECK (source IN ('csv')) NOT VALID;
