# Embeddings API

> Vectors for semantic search in Indian languages and English.

For retrieval (RAG) and search without an API key: turn text into 384 numbers with multilingual-e5-small, so texts that mean the same land close together across about a hundred languages, Hindi, Tamil and the other Indian languages among them. Nothing you send is kept or logged.

Base URL `https://api.dharun.dev`. No API key needed for most endpoints; a free key (https://api.dharun.dev/keys) raises the limits, and the endpoints marked below need one. Answers are JSON, `{ "data": ..., "meta": { ... } }`, and errors are `{ "error": { "code", "message" } }` with a matching HTTP status. Rate limit: 600 units a minute per address without a key, 3000 per key; the `RateLimit-*` headers say what is left.

## Text embeddings

`GET /v1/embed`, also `POST`

Up to 64 texts a request (GET: one or more text parameters; POST: JSON {"texts": [...], "type": ...}). Each comes back as 384 numbers scaled to length 1, so a dot product is the cosine similarity. Embed questions with type=query and the documents searched with type=passage, as the model was trained. Each text is read up to 512 tokens.

POST body: JSON: {"texts": ["..."], "type": "query" or "passage"}, or {"text": "..."}. Send it as `text/plain`, or as JSON `{"text": "..."}` with the other options beside it.

Needs a free API key (https://api.dharun.dev/signup), sent as `Authorization: Bearer <key>` or `X-API-Key`; without one the answer is `401 key_required`. With a key: 500 model requests a day.

What you send is never written to the log, and the answer is not cached.

Parameters:

- `text` (query): A text; repeat for several (or POST them).
- `type` (query): query (default) for questions, passage for the documents searched. One of: query, passage.

Example: https://api.dharun.dev/v1/embed?type=query&text=How+do+I+renew+my+passport%3F&utm_medium=skill
