INSERT INTO documents (filename, file_path, content, created_at, updated_at)
VALUES (:filename, :file_path, :content, :created_at, :updated_at)
ON CONFLICT(filename) DO UPDATE SET
    file_path  = excluded.file_path,
    content    = excluded.content,
    updated_at = excluded.updated_at
