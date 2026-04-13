SELECT
    d.id, d.filename, d.file_path, d.content, d.created_at, d.updated_at
FROM vec_documents vd
JOIN documents d ON d.id = vd.document_id
WHERE vd.embedding MATCH ?
AND   vd.k = ?
ORDER BY vd.distance
