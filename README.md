# Research Agent Backend

Go backend for a document-aware AI research agent.

The backend supports:

- text file uploads
- overlapping document chunking
- local embeddings with Ollama
- semantic retrieval with cosine similarity
- external web search with Tavily
- concurrent local retrieval and web search
- grounded prompt construction
- streamed markdown generation with Ollama

The provided frontend is not included in this public repository because it was supplied as part of the technical test. The backend exposes the endpoints expected by that frontend.

## Architecture

```txt
POST /api/sources
    -> validate file
    -> chunk text
    -> embed chunks
    -> store documents and embeddings

POST /api/research
    -> embed query
    -> retrieve relevant local chunks
    -> search external web sources concurrently
    -> combine evidence
    -> generate grounded report with Ollama
    -> stream markdown response
```

Main packages:

```txt
agent/        research orchestration and prompt construction
embeddings/   embedding interface and Ollama client
llm/          streaming LLM interface and Ollama client
rest/         HTTP routes and handlers
retrieval/    cosine similarity and top-k ranking
sources/      documents, chunking, and in-memory storage
websearch/    external search interface and Tavily client
```

## Setup

Requirements:

- Go
- Ollama
- Tavily API key

Install the required Ollama models:

```sh
ollama pull embeddinggemma
ollama pull qwen3:4b
```

Set the Tavily API key:

```sh
export TAVILY_API_KEY="your-api-key"
```

Optionally configure the Ollama URL:

```sh
export OLLAMA_BASE_URL="http://localhost:11434"
```

Run the backend:

```sh
go run .
```

The API listens on:

```txt
http://localhost:8787
```

## API

### `POST /api/sources`

Accepts multipart form uploads under the repeated field name `files`.

Example:

```sh
curl -X POST http://localhost:8787/api/sources \
  -F "files=@notes.txt"
```

Response:

```json
{
  "uploaded": [
    {
      "name": "notes.txt",
      "size": 1234,
      "type": "text/plain"
    }
  ]
}
```

### `POST /api/research`

Accepts:

```json
{
  "request": "How does elevated temperature affect battery degradation?"
}
```

Example:

```sh
curl -N -X POST http://localhost:8787/api/research \
  -H "Content-Type: application/json" \
  -d '{
    "request": "How does elevated temperature affect battery degradation?"
  }'
```

Returns a streamed markdown response.

## Docker

A Dockerfile is included as an optional way to build the API service.

```sh
docker build -t research-agent-backend .
docker run --rm -p 8787:8787 \
  -e TAVILY_API_KEY="your-api-key" \
  -e OLLAMA_BASE_URL="http://host.docker.internal:11434" \
  research-agent-backend
```

The container expects Ollama to be running outside the container and reachable through `OLLAMA_BASE_URL`.

## Design Decisions

- Documents are split into overlapping word-based chunks.
- Chunk embeddings are generated in batches with Ollama.
- Local retrieval uses cosine similarity and exact top-k ranking.
- Local retrieval and Tavily search run concurrently using goroutines.
- External dependencies are hidden behind small interfaces for testability.
- The in-memory store is protected with `sync.RWMutex`.
- Request cancellation propagates through `context.Context`.
- The agent continues when one retrieval source fails and aborts only when both fail.

## Evaluation Strategy

Retrieval quality can be evaluated on a small labeled query-to-chunk dataset using:

- Recall@k
- MRR@k
- nDCG@k

Generated reports can be evaluated for:

- correctness
- faithfulness to retrieved evidence
- completeness
- source attribution
- uncertainty handling

Useful operational metrics include:

- time to first token
- total response latency
- embedding latency
- web-search latency
- LLM generation latency
- failure rate

## Example Queries

Local document retrieval:

```txt
Why did the Zephyr-91 battery fail?
```

Expected output: a markdown report that cites the uploaded filename and answers from the relevant uploaded chunks.

External research:

```txt
What are recent approaches to physics-informed machine learning?
```

Expected output: a markdown report that summarizes relevant external results and cites source titles and URLs.

Combined local and web evidence:

```txt
How do the mechanisms described in my uploaded document compare with current external research on thermal battery aging?
```

Expected output: a markdown report that compares uploaded evidence with external sources and separates supported findings from limitations.

## Testing

Run:

```sh
go test ./...
go test -race ./...
go vet ./...
```

## Limitations

- in-memory storage only
- linear scan for semantic retrieval
- text files only
- synchronous file ingestion
- no authentication or user isolation
- Ollama and Tavily are external runtime dependencies

## Future Work

- persistent vector storage
- approximate nearest-neighbor search
- upload queue and background ingestion workers
- semantic or tokenizer-aware chunking
- structured citations
- observability and automated evaluation