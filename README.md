# Document RAG System

**English** · [ภาษาไทย](README.th.md)

**Document RAG System** is a web application that answers questions about your Markdown documents using retrieval-augmented generation (RAG). It searches for relevant passages within a selected knowledge base and uses Gemini to generate answers grounded in those passages.

Each answer includes citations to the source files and headings. When the retrieved evidence is insufficient, the system identifies which parts of the question remain unanswered.

[Architecture](#architecture) · [Quick start](#quick-start) · [Demo](#demo) · [HTTP API](#http-api) · [Testing](#testing)

![The initial workspace with python 101 selected, python-guide.md ready to search, and an empty question box](docs/images/document-qa.png)

## Architecture

![Next.js calls the Go API, which stores original files locally, tracks documents in PostgreSQL, searches Qdrant, and calls the Gemini API.](docs/images/architecture.png)

| Component | Role |
| --- | --- |
| Next.js | Lets users manage knowledge bases, upload documents, and ask questions. |
| Go API (Echo) | Indexes documents, searches the selected knowledge base, and checks citations. |
| Gemini API | Embeds documents and questions and generates answers from retrieved passages. |
| Local File Storage | Keeps the original Markdown files in `data/uploads/`. |
| PostgreSQL | Stores knowledge bases, file names, and document status. |
| Qdrant | Stores passages and vectors for semantic search. |

[How indexing and question answering work (in Thai)](ARCHITECTURE.md)

## Quick start

**MVP scope.** The app runs locally in a single workspace without sign-in. Each upload request includes indexing. The browser keeps a separate chat history per knowledge base until you refresh the page. Only the latest question goes to the API.

You’ll need Docker with Docker Compose, Go 1.27.1, Node.js 24 with npm, and a Gemini API key. The commands below use Bash on Linux. Open two terminals in the project root.

**Upgrading an existing installation**

New databases create `knowledge_bases` and `documents.knowledge_base_id` directly. If your database still has `topics` and `documents.topic_id`, back it up and migrate it separately before starting the API. Goose does not rerun previously applied migrations. Keep the existing document IDs so files and vectors remain linked.

Update external clients from `/api/topics` to `/api/knowledge-bases` and from `topic_id` to `knowledge_base_id`. The old routes return 404.

**1. Start the databases and prepare the configuration** in the first terminal.

```bash
docker compose up -d
docker compose ps
cd backend
cp -n .env.example .env
```

Set both values below in `backend/.env`. Choose an answer model available to your account. The default `DB_*` values already match Docker Compose.

```dotenv
GEMINI_API_KEY=your_gemini_api_key
GEMINI_MODEL=gemini-3.6-flash
```

Original files stay in `data/uploads/`. Go sends document text and questions to the Gemini API for embedding, then sends the question and retrieved passages for answer generation.

**2. Start the Go API** in the same terminal from `backend/`. On startup, Go runs Goose migrations and creates or checks the `document_chunks` collection in Qdrant.

```bash
go run ./cmd/api
```

**3. Start the web app** in a second terminal from the repository root.

```bash
cd frontend
npm ci
npm run dev
```

Open [Document RAG System](http://localhost:3000). The [health endpoint](http://localhost:3000/api/health) returns HTTP 200 with `[]` when Next.js can reach the Go API.

<details>
<summary>Local ports and how to restart the existing containers</summary>

| Service | Host port |
| --- | --- |
| Next.js | `3000` |
| Go API | `8080` |
| PostgreSQL | `5433` |
| Qdrant | `6333` for HTTP and `6334` for gRPC |

Press `Ctrl+C` in the Go and Next.js terminals. From the repository root, use `docker compose stop` to stop the databases and `docker compose start` to restart the same containers. Then restart Go and Next.js.

> The current `compose.yml` mounts `rag_postgres` at `/var/lib/postgressql/data`, while PostgreSQL writes to `/var/lib/postgresql/data`. Back up the database before removing or recreating the container. A new container may lose access to the existing data.

</details>

## Demo

Create a knowledge base called **Team A Handbook** and select both files below for upload. The web app sends one request per file. Each file must be a nonempty UTF-8 `.md` file up to 1 MiB.

**`setup.md`**

```markdown
# Setup
Team A uses Go 1.27.1 to develop the API.
```

**`testing.md`**

```markdown
# Testing
Start Docker and run `go test ./...` from the backend directory.
```

When both files are ready, ask the following question.

> Which Go version does the team use, how do I run the tests, and who approves releases?

| Question | Expected result | Evidence |
| --- | --- | --- |
| Go version | Go 1.27.1 | `setup.md` → Setup |
| Test command | Start Docker and run `go test ./...` from `backend/` | `testing.md` → Testing |
| Release approver | The documents leave this unspecified. | Listed in `missing` |

**Check that knowledge bases stay separate.** Create **Team B Handbook** and upload another `setup.md` that specifies a different Go version. Switch back to Team A and repeat the question. All citations should come from Team A.

## HTTP API

<details>
<summary>View all six endpoints and request formats</summary>

Call Next.js at `http://localhost:3000` or Go directly at `http://127.0.0.1:8080`. Replace `:knowledge_base_id` with a UUID returned by the API when you create or list knowledge bases.

| Method | Path | Request or response |
| --- | --- | --- |
| GET | `/api/health` | Check API availability. |
| GET | `/api/knowledge-bases` | List knowledge bases, newest first. |
| POST | `/api/knowledge-bases` | Send `{"name":"Team A Handbook"}` to receive HTTP 201 and the created knowledge base. |
| GET | `/api/knowledge-bases/:knowledge_base_id/documents` | List all documents with status `processing`, `ready`, or `failed`. |
| POST | `/api/knowledge-bases/:knowledge_base_id/documents` | Upload one file in the `file` field of a `multipart/form-data` request. Returns status and indexing counts. |
| POST | `/api/knowledge-bases/:knowledge_base_id/questions` | Send `{"question":"Which Go version does the team use?"}` to receive `knowledge_base_id`, `answers`, and `missing`. |

Each item in `answers` has `text` and `sources`. Each source includes `chunk_id`, `document_id`, `file_name`, and `heading_path`. If the knowledge base has no ready documents, the API returns HTTP 409 with `knowledge_base_has_no_ready_documents`.

</details>

## Testing

Start Docker before running the backend tests. Run each command block from the project root.

**Backend**

```bash
cd backend
go test -count=1 ./...
```

**Frontend**

```bash
cd frontend
npm run lint
npm run build
```

## Roadmap

- [ ] Evaluate retrieval and citation accuracy (RAG evaluation).
- [ ] Index documents in a background worker.
- [ ] Support PDFs with selectable text.
- [ ] Add a CLI for uploading documents and asking questions.
