<script lang="ts">
  import { onMount } from 'svelte';
  import { getStatus, search, loadDocuments } from './lib/api';
  import type { DocumentSearchResult } from './lib/types';

  // ── Status ────────────────────────────────────────────────────────────────
  let docCount = 0;
  let chunkCount = 0;

  async function refreshStatus() {
    try {
      const s = await getStatus();
      docCount = s.document_count;
      chunkCount = s.chunk_count;
    } catch { /* server may not be ready */ }
  }

  onMount(refreshStatus);

  // ── Search ────────────────────────────────────────────────────────────────
  let query = '';
  let topDocuments = 3;
  let results: DocumentSearchResult[] = [];
  let searching = false;
  let searchError = '';
  let hasSearched = false;

  async function handleSearch() {
    const q = query.trim();
    if (!q) return;
    searching = true;
    searchError = '';
    hasSearched = true;
    try {
      results = await search(q, topDocuments);
    } catch (e) {
      searchError = String(e);
      results = [];
    } finally {
      searching = false;
    }
  }

  function onKeydown(e: KeyboardEvent) {
    if (e.key === 'Enter') handleSearch();
  }

  function pct(score: number): number {
    return Math.round(score * 100);
  }

  function chunkPct(distance: number): number {
    return Math.round((1 - distance / 2) * 100);
  }

  // Colour the score badge: green ≥ 70, amber ≥ 40, red < 40
  function scoreClass(score: number): string {
    const p = pct(score);
    if (p >= 70) return 'score-high';
    if (p >= 40) return 'score-mid';
    return 'score-low';
  }

  // ── Load Documents ────────────────────────────────────────────────────────
  let showLoad = false;
  let folder = '';
  let chunkSize = 200;
  let loadMsg = '';
  let loadError = '';
  let loadingDocs = false;

  async function handleLoad() {
    const f = folder.trim();
    if (!f) return;
    loadingDocs = true;
    loadMsg = '';
    loadError = '';
    try {
      const r = await loadDocuments(f, chunkSize);
      loadMsg = `Loaded ${r.documents_loaded} document${r.documents_loaded !== 1 ? 's' : ''} (${r.total_documents} total)`;
      await refreshStatus();
    } catch (e) {
      loadError = String(e);
    } finally {
      loadingDocs = false;
    }
  }
</script>

<!-- ── Markup ─────────────────────────────────────────────────────────────── -->
<div class="app">
  <header>
    <div class="header-inner">
      <div class="brand">
        <svg class="brand-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
          <polyline points="14 2 14 8 20 8"/>
          <line x1="16" y1="13" x2="8" y2="13"/>
          <line x1="16" y1="17" x2="8" y2="17"/>
        </svg>
        <span class="brand-name">Document Search</span>
      </div>
      <div class="stats">
        <span class="stat">{docCount} doc{docCount !== 1 ? 's' : ''}</span>
        <span class="stat-sep">·</span>
        <span class="stat">{chunkCount} chunk{chunkCount !== 1 ? 's' : ''}</span>
      </div>
    </div>
  </header>

  <main>
    <!-- Search bar -->
    <section class="search-section">
      <div class="search-row">
        <input
          class="search-input"
          type="text"
          bind:value={query}
          placeholder="Search your documents…"
          on:keydown={onKeydown}
          disabled={searching}
          aria-label="Search query"
        />
        <button
          class="search-btn"
          on:click={handleSearch}
          disabled={searching || !query.trim()}
        >
          {#if searching}
            <span class="spinner" aria-hidden="true"></span>
            Searching…
          {:else}
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true">
              <circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/>
            </svg>
            Search
          {/if}
        </button>
      </div>

      <div class="search-options">
        <label class="option-label">
          Top documents
          <select bind:value={topDocuments} class="option-select">
            <option value={1}>1</option>
            <option value={3}>3</option>
            <option value={5}>5</option>
            <option value={10}>10</option>
          </select>
        </label>
      </div>
    </section>

    <!-- Error -->
    {#if searchError}
      <div class="alert alert-error">{searchError}</div>
    {/if}

    <!-- Results -->
    {#if results.length > 0}
      <section class="results-section">
        <p class="results-count">{results.length} document{results.length !== 1 ? 's' : ''} matched</p>

        {#each results as doc, rank}
          <article class="doc-card">
            <!-- Document header row -->
            <div class="doc-header">
              <div class="doc-title">
                <span class="doc-rank">#{rank + 1}</span>
                <span class="doc-filename">{doc.filename}</span>
              </div>
              <div class="doc-score {scoreClass(doc.score)}" title="Average relevance of top matching chunks">
                {pct(doc.score)}%
              </div>
            </div>

            <!-- Matching chunks -->
            <div class="chunk-list">
              {#each doc.chunks as chunk, ci}
                <div class="chunk-item" class:chunk-first={ci === 0}>
                  <div class="chunk-header">
                    <span class="chunk-label">chunk {chunk.chunk_index + 1}</span>
                    <span class="chunk-score">{chunkPct(chunk.distance)}%</span>
                  </div>
                  <p class="chunk-content">{chunk.content}</p>
                </div>
              {/each}
            </div>
          </article>
        {/each}
      </section>
    {:else if hasSearched && !searching}
      <p class="empty-state">No results found for <strong>{query}</strong>.</p>
    {/if}
  </main>

  <!-- Load Documents panel -->
  <div class="load-panel" class:open={showLoad}>
    <button class="load-toggle" on:click={() => (showLoad = !showLoad)}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
        <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/>
        <polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/>
      </svg>
      Load Documents
      <svg class="chevron" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" aria-hidden="true">
        <polyline points="18 15 12 9 6 15"/>
      </svg>
    </button>

    {#if showLoad}
      <div class="load-form">
        <div class="load-fields">
          <div class="field">
            <label for="folder-input">Folder path</label>
            <input id="folder-input" type="text" bind:value={folder} placeholder="/path/to/your/documents"/>
          </div>
          <div class="field field-narrow">
            <label for="chunk-size-input">Chunk size (words)</label>
            <input id="chunk-size-input" type="number" bind:value={chunkSize} min="50" max="2000"/>
          </div>
        </div>

        <button class="load-btn" on:click={handleLoad} disabled={loadingDocs || !folder.trim()}>
          {#if loadingDocs}
            <span class="spinner" aria-hidden="true"></span>
            Loading… (this may take a while)
          {:else}
            Load Documents
          {/if}
        </button>

        {#if loadMsg}<p class="load-success">{loadMsg}</p>{/if}
        {#if loadError}<p class="load-error">{loadError}</p>{/if}
      </div>
    {/if}
  </div>
</div>

<!-- ── Styles ─────────────────────────────────────────────────────────────── -->
<style>
  :global(*) { box-sizing: border-box; margin: 0; padding: 0; }

  :global(body) {
    font-family: system-ui, -apple-system, 'Segoe UI', Roboto, sans-serif;
    background: #f0f2f5;
    color: #1c1e21;
    min-height: 100vh;
  }

  .app { display: flex; flex-direction: column; min-height: 100vh; }

  /* ── Header ── */
  header {
    background: #4f46e5;
    color: #fff;
    padding: 0 1.5rem;
    box-shadow: 0 2px 8px rgba(0,0,0,.18);
  }
  .header-inner {
    max-width: 860px; margin: 0 auto; height: 56px;
    display: flex; align-items: center; justify-content: space-between;
  }
  .brand { display: flex; align-items: center; gap: .5rem; font-weight: 700; font-size: 1.05rem; }
  .brand-icon { width: 22px; height: 22px; flex-shrink: 0; }
  .stats { display: flex; align-items: center; gap: .4rem; font-size: .82rem; opacity: .85; }
  .stat-sep { opacity: .5; }

  /* ── Main ── */
  main { flex: 1; max-width: 860px; width: 100%; margin: 0 auto; padding: 2rem 1.5rem; }

  /* ── Search bar ── */
  .search-section { margin-bottom: 1.5rem; }
  .search-row { display: flex; gap: .5rem; }

  .search-input {
    flex: 1; padding: .7rem 1rem; font-size: 1rem;
    border: 2px solid #d1d5db; border-radius: 8px; background: #fff;
    transition: border-color .15s; outline: none;
  }
  .search-input:focus { border-color: #4f46e5; }
  .search-input:disabled { opacity: .6; }

  .search-btn {
    display: flex; align-items: center; gap: .4rem;
    padding: .7rem 1.25rem; background: #4f46e5; color: #fff;
    font-size: .95rem; font-weight: 600; border: none; border-radius: 8px;
    cursor: pointer; transition: background .15s, opacity .15s; white-space: nowrap;
  }
  .search-btn svg { width: 16px; height: 16px; flex-shrink: 0; }
  .search-btn:hover:not(:disabled) { background: #4338ca; }
  .search-btn:disabled { opacity: .55; cursor: not-allowed; }

  .search-options { margin-top: .6rem; display: flex; align-items: center; gap: 1rem; }
  .option-label { display: flex; align-items: center; gap: .4rem; font-size: .85rem; color: #6b7280; }
  .option-select { padding: .2rem .4rem; border: 1px solid #d1d5db; border-radius: 4px; font-size: .85rem; background: #fff; cursor: pointer; }

  /* ── Alert ── */
  .alert { padding: .75rem 1rem; border-radius: 8px; font-size: .9rem; margin-bottom: 1rem; }
  .alert-error { background: #fef2f2; border: 1px solid #fecaca; color: #b91c1c; }

  /* ── Results ── */
  .results-section { display: flex; flex-direction: column; gap: 1rem; }
  .results-count { font-size: .85rem; color: #6b7280; margin-bottom: .25rem; }

  /* ── Document card ── */
  .doc-card {
    background: #fff; border: 1px solid #e5e7eb; border-radius: 12px;
    overflow: hidden; box-shadow: 0 1px 4px rgba(0,0,0,.06);
    transition: box-shadow .15s;
  }
  .doc-card:hover { box-shadow: 0 4px 16px rgba(0,0,0,.1); }

  .doc-header {
    display: flex; align-items: center; justify-content: space-between;
    padding: .9rem 1.25rem; border-bottom: 1px solid #f3f4f6; gap: 1rem;
  }
  .doc-title { display: flex; align-items: center; gap: .6rem; min-width: 0; }

  .doc-rank {
    flex-shrink: 0; width: 26px; height: 26px; border-radius: 50%;
    background: #4f46e5; color: #fff; font-size: .75rem; font-weight: 700;
    display: flex; align-items: center; justify-content: center;
  }
  .doc-filename {
    font-weight: 600; font-size: 1rem;
    white-space: nowrap; overflow: hidden; text-overflow: ellipsis;
  }

  .doc-score {
    flex-shrink: 0; font-size: .85rem; font-weight: 700;
    padding: .25rem .65rem; border-radius: 99px;
  }
  .score-high { background: #dcfce7; color: #15803d; }
  .score-mid  { background: #fef9c3; color: #854d0e; }
  .score-low  { background: #fee2e2; color: #b91c1c; }

  /* ── Chunk list ── */
  .chunk-list { display: flex; flex-direction: column; }

  .chunk-item {
    padding: .85rem 1.25rem;
    border-top: 1px solid #f3f4f6;
  }
  .chunk-item:first-child { border-top: none; }

  .chunk-header {
    display: flex; align-items: center; gap: .5rem; margin-bottom: .4rem;
  }
  .chunk-label {
    font-size: .75rem; font-weight: 600; color: #6b7280;
    background: #f3f4f6; padding: .1rem .45rem; border-radius: 4px;
    text-transform: uppercase; letter-spacing: .03em;
  }
  .chunk-score {
    font-size: .75rem; font-weight: 600; color: #4f46e5;
  }

  .chunk-content {
    font-size: .88rem; line-height: 1.65; color: #374151;
    white-space: pre-wrap; word-break: break-word;
  }

  .empty-state { text-align: center; color: #6b7280; margin-top: 3rem; font-size: .95rem; }

  /* ── Load panel ── */
  .load-panel { border-top: 1px solid #e5e7eb; background: #fff; }
  .load-toggle {
    width: 100%; max-width: 860px; margin: 0 auto;
    display: flex; align-items: center; gap: .5rem;
    padding: .9rem 1.5rem; background: none; border: none;
    font-size: .9rem; font-weight: 600; color: #374151; cursor: pointer; text-align: left;
  }
  .load-toggle svg:first-child { width: 16px; height: 16px; flex-shrink: 0; }
  .load-toggle:hover { color: #4f46e5; }
  .chevron { width: 14px; height: 14px; margin-left: auto; transition: transform .2s; }
  .load-panel.open .chevron { transform: rotate(180deg); }

  .load-form { max-width: 860px; margin: 0 auto; padding: 0 1.5rem 1.5rem; display: flex; flex-direction: column; gap: .75rem; }
  .load-fields { display: flex; gap: .75rem; flex-wrap: wrap; }
  .field { display: flex; flex-direction: column; gap: .3rem; flex: 1; min-width: 220px; }
  .field-narrow { flex: 0 0 160px; min-width: 0; }
  .field label { font-size: .82rem; font-weight: 600; color: #374151; }
  .field input {
    padding: .55rem .75rem; font-size: .9rem; border: 1.5px solid #d1d5db;
    border-radius: 6px; background: #f9fafb; outline: none; transition: border-color .15s;
  }
  .field input:focus { border-color: #4f46e5; background: #fff; }

  .load-btn {
    align-self: flex-start; display: flex; align-items: center; gap: .4rem;
    padding: .6rem 1.2rem; background: #4f46e5; color: #fff;
    font-size: .9rem; font-weight: 600; border: none; border-radius: 6px;
    cursor: pointer; transition: background .15s, opacity .15s;
  }
  .load-btn:hover:not(:disabled) { background: #4338ca; }
  .load-btn:disabled { opacity: .55; cursor: not-allowed; }

  .load-success { font-size: .875rem; color: #15803d; background: #f0fdf4; border: 1px solid #bbf7d0; padding: .5rem .75rem; border-radius: 6px; }
  .load-error   { font-size: .875rem; color: #b91c1c; background: #fef2f2; border: 1px solid #fecaca; padding: .5rem .75rem; border-radius: 6px; }

  /* ── Spinner ── */
  .spinner {
    display: inline-block; width: 14px; height: 14px; flex-shrink: 0;
    border: 2px solid rgba(255,255,255,.4); border-top-color: #fff;
    border-radius: 50%; animation: spin .6s linear infinite;
  }
  @keyframes spin { to { transform: rotate(360deg); } }

  /* ── Responsive ── */
  @media (max-width: 600px) {
    .search-row { flex-direction: column; }
    .search-btn { justify-content: center; }
    .field-narrow { flex: 1; }
  }
</style>
