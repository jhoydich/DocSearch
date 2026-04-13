SELECT
    c.id          AS chunk_id,
    c.chunk_index,
    c.content,
    d.id          AS document_id,
    d.filename,
    d.file_path,
    vc.distance
FROM vec_chunks vc
JOIN chunks   c ON c.id  = vc.chunk_id
JOIN documents d ON d.id = c.document_id
WHERE vc.embedding MATCH ?
AND   vc.k = ?
ORDER BY vc.distance
