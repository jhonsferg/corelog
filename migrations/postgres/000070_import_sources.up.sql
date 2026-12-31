-- Import jobs may come from the export of another tool, not only from CSV.
ALTER TABLE import_jobs DROP CONSTRAINT IF EXISTS import_jobs_source_check;
ALTER TABLE import_jobs ADD CONSTRAINT import_jobs_source_check
    CHECK (source IN ('csv', 'jira', 'trello', 'linear', 'asana', 'clickup'));
