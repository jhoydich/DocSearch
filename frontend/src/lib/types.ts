export interface ChunkResult {
  chunk_id: number;
  chunk_index: number;
  content: string;
  document_id: number;
  filename: string;
  file_path: string;
  distance: number;
}

export interface DocumentSearchResult {
  document_id: number;
  filename: string;
  file_path: string;
  score: number;      // average cosine similarity [0, 1]
  chunks: ChunkResult[];
}

export interface LoadResponse {
  documents_loaded: number;
  total_documents: number;
}

export interface StatusResponse {
  document_count: number;
  chunk_count: number;
}
