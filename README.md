# Document RAG System

Document RAG System is a personal document search and question-answering project built with Go, Qdrant, Gemini, and Google's Agent Development Kit (ADK). Its first release aims to answer questions about Thai and English PDF and Markdown files with citations to the source page or line range.

## Features and development status

- [x] **CLI** — Run `ingest` and `ask` with Cobra.
- [x] **Configuration** — Load settings from `.env`.
- [x] **Single-file ingestion** — Embed chunks from one PDF or Markdown file and store them in Qdrant with their source page or line range.
- [x] **Document retrieval** — Embed the question with Gemini and search active revisions from the manifest in Qdrant.
- [x] **Answers with citations** — Use ADK to answer from retrieved evidence and show the source file and page or line range.
- [x] **Insufficient evidence** — Return a no-data message when the retrieved evidence does not support an answer.
- [x] **Markdown reading** — Read UTF-8 text and preserve the original line range.
- [x] **PDF reading** — Extract text by page, preserve blank pages, and check the page count.
- [x] **PDF inspection** — Use `ingest --inspect` to view extracted text and identify pages with no extractable text.
- [ ] **File indexing** — Split documents into chunks, index them in Qdrant, and use file paths and hashes to skip unchanged files.
- [ ] **Folder sync** — Index new or edited files and remove entries for deleted files.
- [ ] **Cross-language search** — Find relevant passages when the question and document are in different languages, such as a Thai question about an English document.
- [ ] **Citations to original files** — Cite the source filename and PDF page or Markdown line range.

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

3. Follow the [CLI example](IMPLEMENTATION_PLAN.md#smoke-tests) to index one PDF or Markdown file and ask a question in the same trial collection.

Use `go run ./cmd/rag ingest --inspect <file.pdf>` to inspect a local file. The Go PDF reader runs without `.env` or separately installed PDF tools. [PDF inspection and reader tests](IMPLEMENTATION_PLAN.md#document-reader-tests)

## Project documents

- [PRD](PRD.md) describes the v1 scope, requirements, and acceptance criteria in Thai.
- [Implementation plan](IMPLEMENTATION_PLAN.md) tracks development, configuration, and testing in Thai.
