# สถาปัตยกรรม Document RAG System Web

## ภาพรวม

MVP ใช้ Next.js สำหรับหน้าเว็บ และ Go API สำหรับจัดการฐานความรู้ เอกสาร การทำดัชนี และการถามตอบ ระบบทำงานในเครื่องแบบ workspace เดียวโดยไม่ต้องล็อกอิน ฐานความรู้ที่ผู้ใช้เลือกเป็นขอบเขตการค้นของทุกคำถาม

```mermaid
flowchart LR
    Browser["เว็บเบราว์เซอร์"] --> Web["Next.js + assistant-ui"]
    Web -->|"HTTP /api"| API["Go API · Echo"]
    Eval["Go Eval"] -.->|"เรียก use case เดียวกัน"| RAG["Go · ฐานความรู้ เอกสาร และ RAG"]
    API --> RAG
    RAG --> PG["PostgreSQL · ฐานความรู้และสถานะเอกสาร"]
    RAG --> Files["Local File Storage · data/uploads/"]
    RAG --> Qdrant["Qdrant · embeddings และ chunk"]
    RAG --> AI["AI API · embedding และคำตอบ"]
```

หน้าเว็บใช้ TypeScript, shadcn/ui และ assistant-ui โดย [Next.js ส่งต่อคำขอ `/api/*`](frontend/next.config.ts) ไปยัง Go ที่ `127.0.0.1:8080` ส่วน Echo และตรรกะ RAG ทำงานใน [Go process เดียวกัน](backend/cmd/api/main.go) บนเครื่องผู้ใช้ [Docker Compose](compose.yml) รัน PostgreSQL และ Qdrant

เส้นประแสดง [Go Eval](backend/cmd/eval/main.go) ที่เรียก `rag.Service.Ask` ตัวเดียวกับเว็บ โดยใช้ PostgreSQL และ Qdrant ชั่วคราวแยกจากฐานข้อมูลของแอป

## ข้อมูลและเจ้าของข้อมูล

| ข้อมูล | ที่เก็บ | ฟิลด์หลัก |
| --- | --- | --- |
| ฐานความรู้ | PostgreSQL · `knowledge_bases` | `id`, `name`, `created_at` |
| เอกสาร | PostgreSQL · `documents` | `id`, `knowledge_base_id`, `original_name`, `storage_path`, `status`, `created_at`, `updated_at` |
| Markdown ต้นฉบับ | โฟลเดอร์บนเครื่อง | ใช้ `document_id` ตั้งชื่อไฟล์ เก็บชื่อเดิมใน PostgreSQL |
| Chunk และ embedding | Qdrant | Point ID เป็น `chunk_id` ส่วน payload มี `document_id`, `heading_path` และ `text` |

[Migration 001](backend/migrations/001_init.sql) สร้างตาราง `knowledge_bases` และ [Migration 002](backend/migrations/002_documents.sql) สร้างตาราง `documents` โดยให้ `knowledge_base_id` อ้างถึง `knowledge_bases.id` เอกสารแต่ละรายการจึงอยู่ในฐานความรู้ได้เพียงฐานเดียว

ระบบใช้ `gemini-embedding-2` สร้างเวกเตอร์ 768 มิติให้ทั้งข้อความในเอกสารและคำถาม โดยเก็บเวกเตอร์ของเอกสารไว้ใน Qdrant collection เดียว [gemini_embedder.go](backend/internal/ai/gemini_embedder.go)

## อัปโหลดและทำดัชนี

1. Echo รับ Markdown ทีละไฟล์แบบ multipart และจำกัดขนาดคำขอ หน้าเว็บส่งคำขอแยกต่อไฟล์เพื่อแสดงผลสำเร็จหรือข้อผิดพลาดเป็นรายไฟล์
2. Go ตรวจว่าฐานความรู้มีอยู่และไฟล์ `.md` เป็น UTF-8 ที่มีเนื้อหา สร้างรายการเอกสารสถานะ `processing` แล้วบันทึกไฟล์ต้นฉบับตาม `document_id` เขียนลงไฟล์ชั่วคราวและเปลี่ยนเป็นชื่อจริงเมื่อเขียนครบ
3. Go ใช้ Goldmark อ่านลำดับหัวข้อ Markdown แล้วแบ่งเนื้อหาแต่ละหัวข้อเป็นส่วนย่อย (chunk) ขนาดไม่เกิน 1,200 runes โดยพยายามตัดตรงรอยต่อระหว่างย่อหน้า แต่ละ chunk เก็บลำดับหัวข้อไว้ใน `heading_path` สำหรับอ้างอิง [chunk.go](backend/internal/markdown/chunk.go)
4. Go สร้าง embedding ของแต่ละ chunk แล้วบันทึกลง Qdrant ด้วย `wait=true` โดยคำนวณ point ID จาก `document_id` และลำดับของ chunk การเขียนซ้ำที่ตำแหน่งเดิมในเอกสารเดิมจึงอัปเดตจุดเดิม [index.go](backend/internal/qdrant/index.go) · [Qdrant upsert points](https://api.qdrant.tech/api-reference/points/upsert-points)
5. เมื่อ Qdrant ยืนยันว่าบันทึกสำเร็จ Go จึงเปลี่ยนสถานะเอกสารใน PostgreSQL จาก `processing` เป็น `ready` แล้วตอบ `200 OK` [knowledge_bases.go](backend/internal/httpapi/knowledge_bases.go)
6. หากบันทึกไฟล์ต้นฉบับไม่ได้ สร้าง embedding ล้มเหลว ได้เวกเตอร์ไม่ครบทุก chunk หรือเขียนลง Qdrant ไม่สำเร็จ Go จะพยายามเปลี่ยนสถานะเอกสารเป็น `failed` แล้วส่งข้อผิดพลาดกลับไปยังหน้าเว็บ ส่วนการกู้เอกสารที่ค้างอยู่ใน `processing` เมื่อเริ่มระบบใหม่ยังอยู่ในแผนพัฒนา

PostgreSQL เป็นตัวตัดสินว่าเอกสารเปิดให้ค้นได้เมื่อไร แต่ละคำสั่งบันทึกสถานะจบก่อนเรียก AI API หรือ Qdrant หาก Qdrant เขียนได้เพียงบางส่วน ผลค้นจะยังใช้ chunk เหล่านั้นไม่ได้ เพราะเอกสารยังไม่มีสถานะ `ready`

## ถามจากฐานความรู้ที่เลือก

1. ผู้ใช้เลือกฐานความรู้ในหน้าเว็บ [useQuestions](frontend/hooks/use-questions.ts) เก็บข้อความแยกตามรหัสฐานความรู้ในหน่วยความจำ และส่งเฉพาะคำถามปัจจุบันไปยัง Go
2. [HTTP handler](backend/internal/httpapi/question.go) ส่งรหัสฐานความรู้และคำถามให้ [rag.Service.Ask](backend/internal/rag/ask.go) ซึ่งอ่านเฉพาะเอกสารสถานะ `ready` ในฐานนั้นจาก [PostgreSQL](backend/internal/postgres/documents.go) ถ้ายังไม่มีเอกสารพร้อมค้น API จะตอบ `knowledge_base_has_no_ready_documents` ก่อนสร้าง embedding
3. Go สร้าง embedding ของคำถาม แล้วให้ Qdrant กรองตาม `document_id` ของเอกสารที่ได้จาก PostgreSQL ก่อนจัดอันดับด้วย cosine similarity และส่งกลับสูงสุด 5 ส่วน [index.go](backend/internal/qdrant/index.go) · [Qdrant filtering](https://qdrant.tech/documentation/search/filtering/#match-any)
4. เมื่อพบข้อความ Go ส่งคำถามและข้อความเหล่านั้นให้ Gemini ผ่าน ADK Go โดยขอให้แยกคำตอบเป็นรายประเด็นพร้อม `chunk_ids` ที่ใช้อ้างอิง และระบุส่วนที่มีหลักฐานไม่เพียงพอใน `missing` [adk_runner.go](backend/internal/ai/adk_runner.go)
5. `Ask` เก็บเฉพาะคำตอบที่มีแหล่งอ้างอิงและตรวจพบทุก ID ในผลค้นครั้งนี้ แล้วเติมชื่อไฟล์และลำดับหัวข้อใน `sources` ของแต่ละคำตอบ หากไม่มีคำตอบที่ผ่านการตรวจ API จะส่ง `answers` เป็นรายการว่างพร้อมคำอธิบายใน `missing`

`AskResult.RetrievedChunks` เก็บผลค้นตามลำดับจาก Qdrant รวมถึงส่วนที่โมเดลไม่ได้อ้างถึง เพื่อให้ Eval ตรวจการค้นแยกจากคำตอบได้ HTTP handler ส่งกลับเฉพาะ `knowledge_base_id`, `answers` และ `missing`

การตรวจ ID ยืนยันว่าแหล่งอ้างอิงอยู่ในผลค้นของคำถามนั้น ส่วนการตรวจว่าเนื้อหาของแหล่งอ้างอิงรองรับคำตอบจริงหรือไม่ต้องประเมินแยกต่างหาก

## HTTP API

| Method และ path | ข้อมูลที่รับและผลลัพธ์ |
| --- | --- |
| `GET /api/knowledge-bases` | รายการฐานความรู้ |
| `POST /api/knowledge-bases` | รับ `name` และคืนฐานความรู้ที่สร้าง |
| `GET /api/knowledge-bases/{knowledge_base_id}/documents` | เอกสารและสถานะในฐานความรู้ |
| `POST /api/knowledge-bases/{knowledge_base_id}/documents` | รับ multipart field `file` หนึ่งไฟล์และคืนเอกสารเมื่อพร้อมค้น |
| `POST /api/knowledge-bases/{knowledge_base_id}/questions` | รับ `question` และคืน `knowledge_base_id`, `answers` กับ `missing` |

แต่ละรายการใน `answers` มี `text` และ `sources` แต่ละแหล่งมี `document_id`, `file_name`, `heading_path` และ `chunk_id` ใช้ `404` เมื่อไม่พบฐานความรู้, `409` เมื่อฐานความรู้ยังไม่มีไฟล์พร้อมค้น และ `200` เมื่อคำถามประมวลผลสำเร็จแม้หลักฐานมีเพียงบางส่วน

## โครงสร้างที่เสนอสำหรับ MVP

โค้ดปัจจุบันใช้ [หน้าเดียว](frontend/app/page.tsx) สำหรับเลือกฐานความรู้ อัปโหลด และถามคำถาม โดย [useKnowledgeBases](frontend/hooks/use-knowledge-bases.ts) เก็บรหัสฐานที่เลือกไว้ในหน่วยความจำ ฝั่ง Go มี [ตัวจัดการฐานความรู้และเอกสาร](backend/internal/httpapi/knowledge_bases.go) และ [ตัวจัดการคำถาม](backend/internal/httpapi/question.go)

ผังด้านล่างเป็นข้อเสนอสำหรับการแยกส่วนประกอบเมื่อเพิ่ม Eval ส่วนการตั้งค่าและวิธีรันระบบปัจจุบันให้ดู [README](README.th.md#quick-start)

```text
document-rag-system-web/
├── ARCHITECTURE.md
├── README.md                        # ตั้งค่า เปิดเดโม รัน Eval และดูผล
├── compose.yaml                     # web, api, postgres และ qdrant
├── .env.example                     # ชื่อตัวแปรสำหรับ Gemini API key, model IDs, ขนาด vector และ top-k
├── .env                             # ค่าที่ใช้รันบนเครื่อง
├── .gitignore
├── data/
│   └── uploads/                     # Markdown ที่ผู้ใช้อัปโหลด เก็บบนเครื่องตอนรัน
├── eval/
│   ├── cases.json                   # คำถาม ฐานความรู้ และหัวข้ออ้างอิงที่คาดไว้
│   └── fixtures/
│       ├── api-guide/
│       │   ├── setup.md
│       │   └── troubleshooting.md
│       └── other-api-guide/
│           └── troubleshooting.md   # หัวข้อคล้ายกันสำหรับทดสอบการปนข้ามฐาน
├── web/
│   ├── Dockerfile
│   ├── .dockerignore
│   ├── package.json
│   ├── package-lock.json
│   ├── tsconfig.json
│   ├── next.config.ts               # ส่งต่อ /api ไปยัง Go
│   ├── postcss.config.mjs           # ตั้งค่า Tailwind CSS
│   ├── components.json              # ตั้งค่า shadcn/ui
│   ├── app/
│   │   ├── layout.tsx
│   │   ├── globals.css
│   │   ├── page.tsx                 # หน้ารายการฐานความรู้
│   │   └── knowledge-bases/
│   │       └── [knowledgeBaseId]/
│   │           └── page.tsx         # หน้าเอกสารและถามตอบของฐานความรู้
│   ├── components/
│   │   ├── knowledge-base-list.tsx      # สร้างและเลือกฐานความรู้
│   │   ├── knowledge-base-workspace.tsx # ดูแลสถานะเอกสารและแชตของฐานความรู้ที่เปิดอยู่
│   │   ├── upload-form.tsx          # อัปโหลด Markdown และแสดงผลรายไฟล์
│   │   ├── document-list.tsx        # รายชื่อไฟล์และสถานะ
│   │   ├── document-chat.tsx        # assistant-ui และแหล่งอ้างอิงในคำตอบ
│   │   └── ui/                      # คอมโพเนนต์ shadcn/ui ที่ใช้ร่วมกัน
│   │       ├── button.tsx
│   │       └── input.tsx
│   └── lib/
│       ├── api.ts                   # HTTP client และชนิดข้อมูลที่เว็บรับจาก Go
│       ├── chat-adapter.ts           # เชื่อม assistant-ui กับ API สำหรับถามคำถาม
│       └── utils.ts                 # ตัวช่วยจัด className ของ shadcn/ui
└── backend/
    ├── Dockerfile                   # สร้าง executable ของ api และ eval
    ├── .dockerignore
    ├── go.mod
    ├── go.sum
    ├── cmd/
    │   ├── api/
    │   │   └── main.go              # เปิด Echo
    │   └── eval/
    │       └── main.go              # รับตำแหน่งชุดคำถามและแสดงผล Eval
    ├── internal/
    │   ├── bootstrap/
    │   │   ├── config.go            # อ่านค่าตั้งต้นจาก environment
    │   │   └── app.go               # ต่อ Go use case กับ adapters สำหรับ api และ eval
    │   ├── rag/
    │   │   ├── service.go           # Service และชนิดข้อมูลของ use case
    │   │   ├── ports.go             # Interface ของข้อมูล ไฟล์ ดัชนี และ AI
    │   │   ├── knowledge_bases.go   # สร้างฐานความรู้และแสดงรายการฐานความรู้
    │   │   ├── documents.go         # แสดงรายการเอกสารและสถานะในฐานความรู้
    │   │   ├── ingest.go            # บันทึกไฟล์ ทำดัชนี และอัปเดตสถานะ
    │   │   ├── ask.go               # กรองเอกสารตามฐานความรู้ ค้น และตรวจ ID อ้างอิง
    │   │   ├── ingest_test.go
    │   │   └── ask_test.go
    │   ├── httpapi/
    │   │   ├── routes.go            # ลงทะเบียน route กับ Echo
    │   │   ├── knowledge_bases.go   # HTTP handlers สำหรับฐานความรู้
    │   │   ├── documents.go         # HTTP handlers สำหรับอัปโหลดและรายการไฟล์
    │   │   └── questions.go         # HTTP handler สำหรับถามและคืนแหล่งอ้างอิง
    │   ├── postgres/
    │   │   ├── store.go             # สร้าง store ที่ใช้ sqlx
    │   │   ├── knowledge_bases.go   # อ่านและบันทึกฐานความรู้
    │   │   └── documents.go         # อ่านไฟล์ตามฐานความรู้และอัปเดตสถานะ
    │   ├── filestore/
    │   │   └── local.go             # อ่านและบันทึก Markdown บนเครื่อง
    │   ├── markdown/
    │   │   ├── chunk.go             # แบ่ง Markdown ตามหัวข้อ คงลำดับหัวข้อของแต่ละ chunk
    │   │   └── chunk_test.go
    │   ├── qdrant/
    │   │   └── index.go             # upsert และค้นหา vector ภายใต้ document IDs
    │   ├── ai/
    │   │   ├── gemini_embedder.go    # สร้าง embeddings ผ่าน Google Gen AI SDK
    │   │   └── adk_answerer.go      # ให้ ADK Go สร้างคำตอบจากหลักฐานที่ Go ส่งให้
    │   └── evaluation/
    │       └── run.go               # โหลดไฟล์ตัวอย่าง เรียก rag และวัดผลค้นกับแหล่งอ้างอิง
    └── migrations/
        ├── 001_init.sql             # สร้างตาราง knowledge_bases
        └── 002_documents.sql        # สร้างตาราง documents และ foreign key ไปยัง knowledge_bases
```

วาง `.env` ที่ใช้รันจริงไว้ข้าง `compose.yaml` และให้ `.gitignore` กัน `.env` กับไฟล์ใน `data/uploads/` ออกจาก Git ส่วนไฟล์ใน `eval/fixtures/` เป็นชุดข้อมูลตัวอย่างที่เก็บคู่กับ `cases.json` เพื่อให้รัน Eval ซ้ำได้

`cmd/api` และ `cmd/eval` ใช้การตั้งค่าและ adapters จาก `internal/bootstrap` ร่วมกัน ทั้ง HTTP handlers และ Eval เรียก `internal/rag` เพื่อใช้กฎการค้นตามฐานความรู้ชุดเดียวกัน Adapter แต่ละตัวแปลงข้อมูลจาก SDK ให้ตรงกับ interface ของ `rag` โดยฝั่ง AI แยกการสร้าง embeddings ผ่าน Google Gen AI SDK ออกจากการสร้างคำตอบผ่าน ADK Go

```go
func (s *Service) UploadMarkdown(ctx context.Context, knowledgeBaseID, name string, file io.Reader) (Document, error)
func (s *Service) indexDocument(ctx context.Context, doc Document) error
func (s *Service) Ask(ctx context.Context, knowledgeBaseID uuid.UUID, question string) (AskResult, error)
```

`UploadMarkdown` รับผิดชอบบันทึกต้นฉบับและเรียก `indexDocument` ในคำขอเดียว `indexDocument` อ่านต้นฉบับและทำดัชนีจากข้อมูลเอกสารที่บันทึกแล้ว ส่วน `AskResult` มีผลค้นสำหรับ Eval และคำตอบสำหรับ HTTP handler

## ลำดับประกอบและตรวจเดโม

1. ต่อ Compose, migration และหน้าเว็บสร้างฐานความรู้ จากนั้นตรวจว่ารายการเอกสารผูกกับฐานความรู้ถูกต้อง
2. ทำเส้นทางอัปโหลดถึง `ready` แล้วจำลองกรณี embedding ล้มเหลวและ Qdrant เขียนไม่ครบ เอกสารทั้งสองกรณีต้องไม่เข้าผลค้น
3. ทำคำถามผ่านหน้าเว็บ ทดสอบคำถามที่ใช้สองไฟล์ในฐานความรู้เดียวและคำถามที่ตอบได้เพียงบางส่วน
4. เพิ่ม `cmd/eval` กับชุดคำถาม 6–10 ข้อ ให้แต่ละข้อระบุฐานความรู้ ชื่อไฟล์ และหัวข้อที่คาดไว้ ใช้คำสั่งจาก terminal เพื่ออัปโหลดไฟล์ตัวอย่างเข้าฐานความรู้ทดสอบและเรียก `Ask` ตัวเดียวกับที่เว็บใช้
5. ตรวจว่าหลักฐานครบใน `top-k` และตรวจทั้งผลค้นกับแหล่งอ้างอิงจากกรณีสองฐานที่ใช้หัวข้อคล้ายกัน ระบุคำสั่งรัน โมเดล ค่า `k` และผลใน README เกณฑ์สำหรับการปนข้ามฐานคือศูนย์

## หลังเดโมเว็บ

- **Worker** ย้ายการเรียกส่วนทำดัชนีไปที่ worker ใน Go codebase เดียวกัน ให้ API บันทึกไฟล์และงานก่อนตอบ `202 Accepted` ให้ worker ใช้ lease ใน PostgreSQL กู้งาน และใช้ chunk ID ที่คำนวณซ้ำได้เมื่อทำงานเดิมซ้ำ
- **PDF** เพิ่มตัวอ่าน PDF ที่เลือกข้อความได้และแสดงชื่อไฟล์กับเลขหน้าเป็นแหล่งอ้างอิง
- **CLI** เพิ่มคำสั่งอัปโหลดและถามคำถามตามฐานความรู้ผ่าน Go API
- **Reranker** พิจารณาจากกรณีที่ baseline หาแหล่งหลักฐานไม่ครบ แล้วใช้ Eval ชุดเดิมวัดผลเทียบกัน
