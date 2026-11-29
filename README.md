# Document RAG System

**English** · [ภาษาไทย](README.th.md)

Document RAG System is a personal document search and question-answering project built with Go, Qdrant, Gemini, and Google's Agent Development Kit (ADK). Its first release aims to answer questions about Thai and English PDF, Markdown, and TXT files with citations to the source page or line range.

## Features and development status

| Status | Features |
|---|---|
| Implemented | Cobra CLI with `ingest` and `ask` command stubs, `.env` configuration, a Qdrant connection check, and Gemini document embeddings for test inputs. |
| In progress (M0) | Add query embeddings and run smoke tests for Qdrant, Gemini, the PDF tools, and ADK. |
| Planned for v1 | Import and sync PDF, Markdown, and TXT files. Search Thai and English documents with Qdrant and answer questions with source citations using ADK. |

The planned v1 commands are `rag ingest ./docs` to import documents and `rag ask "What is the default timeout?"` to ask a question.

## Getting started

Open Git Bash at the project root and use Go 1.27.1 or newer. You can view the CLI help before setting up the services.

```bash
go run ./cmd/rag --help
```

To try the service integration, install Docker with Compose and use a Gemini API key.

1. If you don't have a `.env` file, copy the example. Set `GEMINI_API_KEY` in `.env`.

   ```bash
   cp .env.example .env
   ```

2. Start Qdrant.

   ```bash
   docker compose -f compose.yml up -d
   ```

3. Run the [CLI and integration smoke tests](IMPLEMENTATION_PLAN.md#smoke-tests) to check Qdrant and Gemini.

## Project documents

- [PRD](PRD.md) describes the v1 scope, requirements, and acceptance criteria in Thai.
- [Implementation plan](IMPLEMENTATION_PLAN.md) tracks development, configuration, and testing in Thai.
