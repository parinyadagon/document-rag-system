# แผน implement Document RAG System v1

- วันที่: 26 พฤศจิกายน 2026
- อัปเดตล่าสุด: 9 ธันวาคม 2026
- อ้างอิง: [PRD](PRD.md)
- สถานะ: แผนงานสำหรับผู้ใช้ implement เอง เกณฑ์จบแต่ละระยะต้องยืนยันด้วยผลทดสอบจริง

แผนนี้ครอบคลุม Document RAG System v1 ซึ่งเริ่มใช้งานผ่าน CLI โดยแยกส่วนค้นหาและสร้างคำตอบให้ต่อยอดเป็น API และ UI ได้ในภายหลัง

## 1. ลำดับงาน

ใช้ M0 ถึง M7 เป็นลำดับส่งมอบหลัก เดโมใช้ข้อความตัวอย่างเพื่อทดสอบการค้นหา (M4) และการตอบพร้อมอ้างอิง (M5) งาน M1–M3 จะนำไฟล์จริงเข้ามาใช้ในขั้นตอนเหล่านี้

| ระยะ | ทำอะไร | ใช้วิธีไหน | เพราะอะไร |
|---|---|---|---|
| M0 | เตรียมโปรเจกต์และตรวจเครื่องมือ | Go module เดียว, Cobra CLI, config จาก `.env`, Qdrant Docker และทดสอบ API ด้วย input สั้น | พบปัญหา SDK, โมเดล และเครื่องมือก่อนต่อ flow ทั้งระบบ |
| M1 | อ่านเอกสารพร้อมตำแหน่ง | อ่าน Markdown ด้วย Go และ PDF ด้วย `ledongthuc/pdf` | ตำแหน่งอ้างอิงต้องถูกตั้งแต่ขั้นอ่าน |
| M2 | แบ่ง chunk และกำหนดข้อมูลร่วม | แบ่งตามย่อหน้า จำกัดด้วย Unicode characters และตรวจ tokens | รักษาเนื้อหาที่เกี่ยวข้องกันและรองรับภาษาไทย |
| M3 | นำเข้าไฟล์เดียวอย่างครบวงจร | Hash, revision, Qdrant และ manifest ที่บันทึกแบบ atomic | รองรับ retry และรักษาข้อมูลเดิมเมื่ออัปเดตล้มเหลว |
| M4 | ค้นและแสดงหลักฐาน | Query embedding, top 6 และ filter active revisions | ตรวจคุณภาพค้นหาได้แยกจากคุณภาพคำตอบ |
| M5 | ต่อ ADK สร้างคำตอบ | Agent ตัวเดียว, session ชั่วคราว และ structured output | ควบคุมแหล่งข้อมูลและตรวจอ้างอิงก่อนแสดงผล |
| M6 | ซิงก์โฟลเดอร์ | สแกนให้ครบ แล้วเปรียบเทียบรายการไฟล์กับ manifest | ป้องกันการลบข้อมูลเพราะอ่านโฟลเดอร์ไม่สำเร็จ |
| M7 | ตรวจรับและเตรียมใช้จริง | ชุดคำถามที่รู้คำตอบ กรณีล้มเหลว และคู่มือ rebuild | พิสูจน์พฤติกรรมตาม PRD และทำให้ดูแลเองได้ |

เกณฑ์จบ M0 ครอบคลุมการตรวจ dependencies และ API ส่วน M4 และ M5 จะตรวจผลค้นหาและคำตอบกับไฟล์จริง

### 1.1 ความคืบหน้าจาก repository

สถานะ ณ 9 ธันวาคม 2026

| ส่วน | มีแล้ว | ยังต้องทำ |
|---|---|---|
| CLI และ config | Cobra `ingest` และ `ask` โหลด config 8 ค่าจาก `.env` ส่วน `ingest --inspect` อ่าน PDF ในเครื่องโดยตรง | ตรวจ arguments, config และขอบเขต docs root |
| ตัวอ่านเอกสาร | อ่าน Markdown พร้อมช่วงบรรทัด อ่านและตรวจ PDF รายหน้าด้วย `ingest --inspect` | เพิ่มผลตรวจช่วงบรรทัดให้ Markdown |
| `ingest` | นำเข้า PDF หรือ Markdown หนึ่งไฟล์ลง Qdrant ข้าม embedding สำหรับไฟล์เดิม และล้าง revision ที่ค้างก่อนเริ่มนำเข้า | ซิงก์โฟลเดอร์ |
| `ask` และ retrieval | สร้าง query embedding แล้วค้นด้วย `SearchChunks` สูงสุด 6 รายการ โดยกรอง `demo-v2` | อ่าน active revisions จาก manifest, ตั้งค่า top-k และรองรับช่วงบรรทัด |
| สร้างคำตอบ | ADK ใช้หลักฐานที่ค้นมา ส่ง source IDs กลับให้ Go แสดงชื่อไฟล์และเลขหน้า | ตรวจคำตอบกับไฟล์จริงและปรับข้อความกรณีหลักฐานไม่พอให้ตรง PRD |

- ทดสอบ `ask` กับ Qdrant และ Gemini จริงแล้วทั้งคำถามที่มีคำตอบพร้อมอ้างอิงและคำถามที่หลักฐานไม่พอ ดู [ผลเดโม](#smoke-tests)
- `go test ./... -count=1 -v` ผ่านใน Git Bash ด้วย `CGO_ENABLED=0` และ `PATH` ที่มีเฉพาะ Go ดู [Document reader tests](#document-reader-tests)
- เทสต์ที่เรียก Qdrant และ Gemini ใช้ build tag `integration` มีคำสั่งใน [Smoke tests](#smoke-tests)
- การตรวจครั้งก่อนยืนยัน CLI help, รูปแบบ Compose และการ compile integration tests

เวอร์ชันที่พบจากไฟล์และ Go toolchain:

| ส่วน | เวอร์ชัน |
|---|---|
| Go toolchain และ `go.mod` | 1.27.1 |
| Cobra | v1.10.2 |
| godotenv | v1.5.1 |
| Qdrant Go client | v1.20.3 |
| Google GenAI SDK | v1.79.1 |
| Google ADK for Go | v2.8.0 |
| `ledongthuc/pdf` | `v0.0.0-20261125152515-e8918f005efa` |
| Qdrant image ใน Compose | v1.20.2 |

เวอร์ชัน Qdrant ที่กำลังรันยังต้องตรวจเพิ่ม

## 2. รูปแบบโค้ดและเครื่องมือ

### 2.1 โครงสร้างที่เสนอ

ตารางแยกไฟล์ที่มีแล้วกับไฟล์ที่ต้องเพิ่มตามระยะ:

| ตำแหน่ง | หน้าที่ | สถานะ |
|---|---|---|
| `cmd/rag/main.go` | เรียก Execute, แสดง error และกำหนด exit code | มีแล้ว |
| `cmd/rag/root.go` | ประกอบ commands, persistent flag และโหลด config ก่อน RunE | มีแล้ว |
| `cmd/rag/ingest.go` | รับ path และเรียก flow นำเข้า | บันทึกข้อมูลตัวอย่าง และใช้ `--inspect` ตรวจผลอ่าน PDF |
| `cmd/rag/ask.go` | รับคำถามและเรียก flow ค้นหา/สร้างคำตอบ | ค้นและตอบจากข้อมูลตัวอย่างพร้อมอ้างอิง |
| `internal/config/config.go` | โหลด `.env` เป็น Config struct | ใช้กับ `ask` และ `ingest` โหมดนำเข้า |
| `internal/rag/gemini.go` | Gemini client และ embeddings | มี `NewGeminiClient`, `EmbedDocument` และ `EmbedQuery` ส่วนการนับ tokens ยังต้องทำ |
| `internal/rag/qdrant.go` | Qdrant client และ point operations | มี `NewQdrantClient` และ `SeedDemoPoint` |
| `internal/rag/qdrant_test.go` | Integration test ของ HealthCheck | มีแล้ว ใช้ build tag integration |
| `internal/rag/gemini_integration_test.go` | Integration test ของ document embeddings ไทย/อังกฤษ | มีแล้ว ใช้ build tag integration |
| `internal/rag/types.go` | ข้อมูลเอกสาร chunk และคำตอบเมื่อจำเป็นต้องใช้ร่วมกัน | ตามแผน M1–M5 |
| `internal/rag/extract.go` | อ่าน PDF และ Markdown พร้อมตำแหน่งต้นฉบับ | มี `TextBlock`, `ReadTextFile` และ `ReadPDF` |
| `internal/rag/extract_test.go`, `internal/rag/extract_pdf_test.go` | ตรวจข้อความ ตำแหน่งต้นฉบับ และกรณีที่อ่านไฟล์ไม่ได้ | รวมเทสต์การยกเลิกระหว่างหน้าและการทิ้งข้อความบางส่วนเมื่อหน้าใดอ่านไม่ได้ |
| `internal/rag/testdata/` | เก็บ PDF ตัวอย่างสำหรับเทสต์ตัวอ่าน | มี PDF ภาษาไทย อังกฤษ หน้าว่าง และรูปภาพล้วน |
| `internal/rag/chunk.go` | แบ่งข้อความและคงตำแหน่งต้นฉบับ | ตามแผน M2 |
| `internal/rag/manifest.go` | โหลด บันทึก และตรวจ manifest | ตามแผน M3 |
| `internal/rag/ingest.go` | นำเข้าไฟล์และซิงก์โฟลเดอร์ | ตามแผน M3/M6 |
| `internal/rag/retrieve.go` | `SearchResult` และ `SearchChunks` | ใช้ค้น point ตัวอย่าง |
| `internal/rag/answer.go` | เรียก ADK และตรวจคำตอบ | ใช้สร้างคำตอบและตรวจ source IDs ในเดโม |
| `testdata/` | ไฟล์ตัวอย่างและคำถามที่รู้คำตอบ | ตามแผน |
| `compose.yml` | Qdrant พร้อม named volume และ ports ที่ localhost | มีแล้ว |
| `.env.example` | Config 8 ค่าที่ loader ปัจจุบันอ่าน | มีแล้ว |

ใช้ `package main` ร่วมกันใน `cmd/rag` แยก config ไว้ใน `internal/config` และเก็บการเชื่อมบริการกับงาน RAG ใน `internal/rag` สร้างไฟล์เพิ่มเมื่อถึงระยะที่ใช้

ใช้ struct และ function ตรง ๆ โดยแยก Retrieve กับ Answer ออกจากการพิมพ์ CLI หากต้องจำลองความล้มเหลว ให้ inject function หรือ interface ขนาดเล็กเฉพาะจุดที่เรียกบริการภายนอก

### 2.2 เครื่องมือที่เลือก

| งาน | วิธีเริ่มต้น | เหตุผล |
|---|---|---|
| CLI | `github.com/spf13/cobra` | ใช้ subcommands, argument validation, persistent flags และ help ตามเครื่องมือที่ผู้ใช้เลือก |
| Config | Package `internal/config` ใช้ `.env` ผ่าน `github.com/joho/godotenv` แล้วอ่านด้วย `os.Getenv` | ใช้ loader แบบง่ายตามที่ผู้ใช้เลือก แปลงชนิดและตรวจค่าที่ต้องใช้ |
| API key | `GEMINI_API_KEY` จาก environment และส่งให้ SDK อย่างชัดเจน | ใช้ credential เดียวกันได้ทั้ง embedding client และ ADK |
| Embedding | Official SDK `google.golang.org/genai` | เรียก Gemini Embedding 2 และใส่คำกำกับงานในข้อความ |
| Answer agent | ADK Go `google.golang.org/adk/v2` | ใช้ ADK ตามขอบเขตที่ตกลง และกำหนด output schema ได้ |
| Vector database | Official Qdrant Go client | ใช้ payload filter และ point operations โดยตรง |
| PDF | อ่านด้วย `github.com/ledongthuc/pdf` | อ่านทีละหน้าใน Go และเก็บเลขหน้าต้นฉบับ |
| Hash | `crypto/sha256` | ตรวจเนื้อหาที่เปลี่ยนได้โดยไม่พึ่งเวลาแก้ไขไฟล์ |
| Point ID | Deterministic UUID เช่นใช้ `github.com/google/uuid` | Upsert ซ้ำเป็น point เดิม และไม่ต้องเขียนรูปแบบ UUID เอง |
| Lock | OS file lock เช่น `github.com/gofrs/flock` | รองรับการกัน process ซ้อนและมี implementation สำหรับ Windows |
| Atomic manifest | Atomic writer ที่รองรับ Windows เช่น `github.com/natefinch/atomic` | รักษา manifest เดิมเมื่อเขียนใหม่ไม่สำเร็จ |
| Tests | Go `testing` และ integration tests กับ Qdrant | ตรวจ logic ในเครื่องได้ และพิสูจน์ filter/updates กับฐานข้อมูลจริง |

Packages สำหรับ lock และ atomic write เป็นข้อเสนอ ต้องทดสอบกับ Windows ก่อนยึดเป็น dependency ถาวร

Cobra และ `.env` เป็นข้อกำหนดที่ผู้ใช้เลือกแล้ว ใช้ `godotenv.Load` กับไฟล์ที่เลือกเพียงไฟล์เดียว โดย environment ที่มีอยู่แล้วมีลำดับความสำคัญสูงกว่าค่าในไฟล์ ([Cobra](https://github.com/spf13/cobra), [godotenv](https://github.com/joho/godotenv))

Manifest ยังคงเป็น JSON ตาม PRD เพราะเป็นสถานะดัชนีที่ระบบบันทึก ไม่ใช่ไฟล์ config ของผู้ใช้

เอกสาร ADK ปัจจุบันระบุ Go 1.26.10 ขึ้นไปสำหรับ ADK Go v2 ตรวจเวอร์ชันใน `go.mod` ของ SDK ที่เลือกและ pin dependencies เมื่อเริ่มงาน อย่าใช้ตัวอย่าง import ของ ADK v1 ปนกับ v2 ([ADK Go quickstart](https://adk.dev/get-started/go/))

Go ระบุว่า `os.Rename` ไม่รับประกัน atomic บนระบบที่ไม่ใช่ Unix จึงต้องตรวจวิธีแทนที่ไฟล์บน Windows โดยเฉพาะ ([Go os.Rename](https://pkg.go.dev/os#Rename), [atomic writer](https://github.com/natefinch/atomic), [Windows file lock](https://github.com/gofrs/flock/blob/main/flock_windows.go))

## 3. M0: เตรียมโปรเจกต์และตรวจ dependencies

### งานและวิธีทำ

เครื่องหมายเสร็จหมายถึงมี implementation หรือผลตรวจตามรายการนั้น งาน M0 ที่ยังเปิดอยู่รวมถึงการ resolve path ของ docs root และการนับ tokens

- [x] สร้าง Go module และ Cobra root command พร้อม subcommands `ingest` และ `ask` โดยใช้ `RunE` และ argument validation
- [x] เพิ่ม persistent flag `--env-file` ค่าเริ่มต้น `.env` และโหลดค่าผ่าน `PersistentPreRunE` ก่อนสร้าง clients ของคำสั่งที่ทำงานจริง
- [x] ให้ `--help` แสดงได้โดยไม่ต้องมี `.env`, API key หรือการเชื่อมต่อ Qdrant
- [x] โหลดไฟล์ `.env` ที่เลือกด้วย `godotenv.Load` หากไฟล์หายหรืออ่านไม่ได้ ให้แจ้ง error พร้อม path ของไฟล์
- [x] ใช้ `internal/config.Config` อ่าน environment ที่ตั้งไว้แล้วก่อนค่าจาก `.env` โดย loader แบบง่ายยังไม่มี fallback defaults ของค่าบริการ
- [x] เพิ่ม config สำหรับ API key, docs root, Qdrant, embedding และ generation
- [ ] ตรวจ config ให้ครบก่อนสร้าง clients ปัจจุบันตรวจ port, dimensions, API key และ embedding model ใน loader ส่วน docs root ตรวจใน handlers และ host/collection ยังไม่ได้ตรวจค่าว่าง
- [ ] Resolve path ของ docs root และ state directory เทียบกับไดเรกทอรีของ `.env` แล้วเก็บ root ที่ resolve แล้วใน manifest
- [x] สร้าง `compose.yml` สำหรับ Qdrant พร้อม named volume บน Windows และ bind ports 6333/6334 เฉพาะ localhost รูปแบบ Compose ผ่านการตรวจแล้ว
- [x] สร้าง NewQdrantClient จาก config, เรียก HealthCheck ใน CLI และเพิ่ม integration test
- [ ] ยืนยัน TestQdrantConnection กับ service จริง รวมกรณีติดต่อไม่ได้
- [x] ตรวจว่า `ingest --inspect` อ่าน PDF ได้ด้วยไลบรารี Go
- [x] สร้าง `NewGeminiClient` และ `EmbedDocument` สำหรับ Gemini Embedding 2 พร้อม integration test ข้อความไทยและอังกฤษ
- [x] ยืนยัน `TestGeminiEmbedding` กับ Gemini จริงเมื่อ 7 ธันวาคม 2026 ได้ embedding ขนาด 3,072 มิติทั้งเอกสารและคำถาม
- [x] เพิ่ม `EmbedQuery` สำหรับ `ask` โดยใส่คำกำกับ `task: question answering` ในข้อความ
- [x] ทดสอบ ADK เรียก generation model ที่ตั้งไว้และอ่าน JSON ตาม schema จากหลักฐานตัวอย่าง
- [x] บันทึก Go version, dependency versions และ Qdrant image tag ที่พบใน repository ตามตารางส่วน 1.1
- [ ] ตรวจเวอร์ชันของ Qdrant service ที่เรียกจริง
- [x] เพิ่ม `.env.example` และ `.gitignore` สำหรับไฟล์ env ที่ใช้งานจริง, state และ build output โดยเก็บ `.env.example` ใน repository ได้

ใช้ `gemini-embedding-2` สำหรับ embedding เอกสารและคำถาม การเปลี่ยน embedding model ภายหลังต้องสร้างดัชนีใหม่

ตัวอย่างรูปแบบคำสั่ง v1 เมื่อใช้ `.env` ค่าเริ่มต้นหรือระบุไฟล์ env เอง

```bash
rag ingest ./docs/setup.pdf
rag ask "ตั้งค่า timeout อย่างไร?"
rag --env-file C:/path/to/project/.env ask "ตั้งค่า timeout อย่างไร?"
```

ค่าที่มีใน `.env.example` และ loader ปัจจุบัน:

```dotenv
GEMINI_API_KEY=your_api_key
GEMINI_GENERATION_MODEL=gemini-3.8-flash
RAG_DOCS_ROOT=./docs
RAG_STATE_DIR=./.rag
QDRANT_HOST=127.0.0.1
QDRANT_GRPC_PORT=6334
QDRANT_COLLECTION=rag_docs
GEMINI_EMBEDDING_MODEL=gemini-embedding-2
GEMINI_EMBEDDING_DIMENSIONS=3072
```

ค่าที่ต้องเพิ่มเมื่อถึงส่วนที่ใช้:

| ตัวแปร | ใช้ทำอะไร | ระยะ |
|---|---|---|
| `RAG_TOP_K=6` | จำนวนผลค้นหา พร้อม field `TopK int` และการตรวจค่าบวกใน config.Load | M4 |
| `RAG_CHUNK_SIZE=1500`, `RAG_CHUNK_OVERLAP=200` | เป้าหมายขนาด chunk และ overlap | M2 |
| `RAG_STATE_DIR=./.rag` | ที่เก็บ manifest และ lock | M3 |

หากไม่ระบุ `--env-file` จะโหลด `.env` ใน working directory ปัจจุบัน Loader ปัจจุบันยังเก็บ docs root เป็นข้อความตาม env การ resolve paths เทียบกับไฟล์ env และการตรวจว่า positional path อยู่ใน docs root ยังต้องทำเพิ่ม

Loader ตรวจว่า API key มีค่า, embedding model เป็น `gemini-embedding-2`, gRPC port เป็นจำนวนเต็มช่วง 1–65535 และ embedding dimensions เป็นจำนวนเต็มช่วง 128–3072 ส่วน `ingest` และ `ask` ตรวจว่า `RAG_DOCS_ROOT` มีค่าก่อนเรียกบริการ

### Smoke tests

หลังตั้งค่า `.env` และเปิด Qdrant ตาม README ให้รันจากโฟลเดอร์โปรเจกต์ด้วย Git Bash โดยแทน `./docs/guide.pdf` ด้วยไฟล์ PDF หรือ Markdown จริงภายใน `RAG_DOCS_ROOT` ใช้ collection ทดลองใหม่กับ `RAG_STATE_DIR` ของคลังนั้น

```bash
QDRANT_COLLECTION=rag_document_manifest_trial RAG_STATE_DIR=.rag/document-trial \
  go run ./cmd/rag ingest ./docs/guide.pdf
```

`ingest` เก็บกวาด revision ที่อยู่นอกชุด active revisions ใน manifest ก่อนเช็กว่าไฟล์เดิมข้ามได้ไหม โดยเก็บ points ที่ไม่มี path หรือ revision ไว้ เมื่อไฟล์เปลี่ยน `ingest` จะ upsert รุ่นใหม่ บันทึก active revision แล้วลบ points ของ revision ก่อนหน้า หากลบล้มเหลว คำสั่งจะรายงาน error และรอบถัดไปจะเก็บกวาด points ที่ค้าง สำหรับ `ask` คำสั่งด้านล่างใช้ข้อมูลเดโมที่เคยบันทึกไว้ใน `rag_demo_v2`

```bash
go run ./cmd/rag ask "ค่า timeout เริ่มต้นเท่าไร?"
```

ผลที่ได้จาก `ask` เมื่อทดสอบกับ Qdrant และ Gemini

```text
Qdrant connection successful
Query embedding created successfully: dimensions=3072
ค่า timeout เริ่มต้นของระบบคือ 30 วินาที
- setup.pdf page 3
```

ลองถามเรื่องที่ไม่มีในข้อมูลตัวอย่าง

```bash
go run ./cmd/rag ask "ระบบมีนโยบายสำรองข้อมูลอย่างไร?"
```

เดโมคืน `not found data in document` โดยไม่มีรายการอ้างอิง และจบคำสั่งด้วย exit code `0` ข้อความภาษาไทย `ไม่พบข้อมูลในเอกสาร` ยังเป็นงานของ M5

ใช้คำสั่งแรกเพื่อ compile โค้ดและ integration tests จากนั้นเรียก test ที่ตรงกับบริการที่ต้องการตรวจ

```bash
go test -tags=integration -run '^$' ./...
go test -tags=integration -run '^TestQdrantConnection$' -count=1 -v ./internal/rag
go test -tags=integration -run '^TestGeminiEmbedding$' -count=1 -v ./internal/rag
go test -tags=integration -run '^TestDeleteInactiveRevisionPoints$' -count=1 -v ./internal/rag
```

เทสต์เหล่านี้ใช้ build tag `integration` โดย `TestQdrantConnection` และ `TestGeminiEmbedding` โหลด `../../.env` จาก directory ของ package ส่วน `TestDeleteInactiveRevisionPoints` ใช้ collection ชั่วคราวบน Qdrant ที่ `127.0.0.1:6334` และตรวจ cleanup ผ่าน `ingest` ของไฟล์เดิม

### เหตุผลและเกณฑ์จบ

จบ M0 เมื่อเครื่องมือและ clients ติดต่อได้จริง ข้อผิดพลาดจาก config หรือ credential ต้องอ่านเข้าใจได้ และยังไม่มีการนำเข้าเอกสารจริงทั้งคลัง

Qdrant แนะนำ persistent storage สำหรับการรันในเครื่อง และระบุการใช้ named volume บน Windows ([Qdrant quickstart](https://qdrant.tech/documentation/quickstart/))

## 4. M1: อ่านเอกสารพร้อมแหล่งอ้างอิง

### งานและวิธีทำ

- [x] เตรียม PDF ภาษาไทยและอังกฤษ พร้อมเคสหน้าว่าง รูปภาพล้วน และไฟล์เสีย เทสต์สร้างไฟล์เสียในโฟลเดอร์ชั่วคราว
- [x] อ่าน Markdown ด้วย `ReadTextFile` ตรวจ UTF-8 และรักษาข้อความต้นฉบับพร้อมช่วงบรรทัดที่เริ่มจาก 1
- [x] อ่าน PDF ต้นฉบับครั้งเดียว แล้วส่ง bytes ให้ `ledongthuc/pdf` อ่านทีละหน้าใน Go
- [x] ใช้กรอบเวลา 30 วินาที ตรวจ `context` ก่อนอ่านและหลังไลบรารีคืนผลในแต่ละหน้า การอ่านหน้าที่เริ่มแล้วอาจใช้เวลาเกินกรอบนี้
- [x] อ่านหน้าตามจำนวนที่ parser รายงาน ตรวจหน้าที่หาย และเก็บหน้าว่างไว้ตามลำดับจริง
- [x] คืน `TextBlock` ที่มีข้อความและ path ต้นฉบับ พร้อมเลขหน้า PDF หรือช่วงบรรทัด Markdown
- [x] ทดสอบ PDF เสีย ไฟล์หาย PDF รูปภาพล้วน และการยกเลิกระหว่างหน้า กรณีผิดพลาดไม่คืนข้อความบางส่วน
- [x] แสดงข้อความรายหน้าด้วย `ingest --inspect` พร้อมระบุเลขหน้าที่ดึงข้อความไม่ได้
- [x] ตรวจข้อความภาษาไทยและเลขหน้าจาก PDF ใน `testdata` ด้วย CLI
- [ ] เพิ่มผลสำหรับตรวจช่วงบรรทัดของ Markdown

เมื่อทำ M3 ให้ flow นำเข้าใช้ bytes ชุดเดียวกันสำหรับคำนวณ hash และดึงข้อความ ปัจจุบัน `ReadPDF` เก็บ bytes ไว้ใช้ภายในตัวอ่าน

ตัวอ่านแปลงคำสั่งขึ้นบรรทัดใหม่เป็น newline โดยตรง ส่วนข้อความจาก PDF ใช้ encoding ของฟอนต์ในหน้า วิธีนี้รักษาอักขระไทยในไฟล์ทดสอบที่ฟอนต์ใช้ byte `0x0A` แทนสระ

เปิดเทียบผลที่ดึงได้กับ PDF ต้นฉบับ โดยตรวจลำดับข้อความ อักขระภาษาไทย และเลขหน้าที่ใช้เป็นแหล่งอ้างอิงก่อนต่อ embedding

### Document reader tests

รันจากโฟลเดอร์หลักของโปรเจกต์ใน Git Bash เทสต์ตัวอ่านใช้ไฟล์ที่มีอยู่ใน repo และไลบรารี Go

```bash
go test ./... -count=1 -v
```

ใช้ `ingest --inspect` ดูข้อความและเลขหน้าที่ดึงข้อความไม่ได้ โหมดนี้ใช้ได้โดยไม่ต้องมี `.env` หรือ credentials

```bash
go run ./cmd/rag ingest --inspect internal/rag/testdata/blank-middle-page.pdf
```

ผลตรวจล่าสุดผ่านเมื่อกำหนด `CGO_ENABLED=0` และให้ `PATH` มีเฉพาะ Go ครอบคลุมข้อความไทย หน้าว่าง PDF เสีย รูปภาพล้วน ไฟล์หาย และการยกเลิกระหว่างหน้า

ลอง `ingest --inspect` กับไฟล์ภาษาไทยใน repository ได้ 2 หน้า หน้า 1 มีข้อความ `คู่มือติดตั้ง` และหน้า 2 มีข้อความ `ระบบจะรอ 30 วินาที` [ไฟล์ทดสอบภาษาไทย](internal/rag/testdata/thai%20setup.pdf)

### เหตุผลและเกณฑ์จบ

เลขหน้าและบรรทัดเป็นข้อมูลต้นทางที่สร้างใหม่จากคำตอบของโมเดลไม่ได้ จบ M1 เมื่อข้อความทุก fixture ที่รองรับย้อนกลับไปยังหน้า/บรรทัดที่ถูกต้องได้ และไฟล์ที่อ่านไม่ได้รายงานสาเหตุชัดเจน

เชื่อมกับ PRD: FR-02, FR-07 และ AC-12 ถึง AC-13 ส่วน AC-01, AC-03 และ AC-04 จะตรวจครบหลังต่อค้นหาและคำตอบ

## 5. M2: แบ่ง chunk และกำหนดข้อมูลร่วม

### งานและวิธีทำ

- [ ] กำหนด struct สำหรับ `Location`, `TextBlock`, `Chunk`, `Evidence`, `Answer` และข้อมูล manifest ตามที่ใช้งานจริง
- [ ] แบ่งตามย่อหน้าก่อน แล้วแบ่งย่อยเมื่อเกินเป้าหมายประมาณ 1,500 Unicode characters
- [ ] ใช้ rune boundaries เมื่อจำเป็นต้องตัดข้อความ ไม่ตัดตาม byte หรือจำนวนคำที่คั่นด้วยช่องว่าง
- [ ] ใช้ overlap ประมาณ 200 characters และบังคับให้ตำแหน่งเริ่ม chunk ถัดไปเดินหน้าเสมอ
- [ ] จำกัด PDF chunks ให้อยู่หน้าเดียวกัน ส่วน Markdown เก็บตำแหน่งช่วงต้นฉบับก่อนปรับช่องว่าง
- [ ] รวมเวอร์ชันตัวอ่าน กติกา chunk รูปแบบข้อความสำหรับ embedding ชื่อโมเดล และ dimensions ไว้ใน `index_signature`
- [ ] กำหนด revision จาก path, content hash และ index signature ด้วยรูปแบบข้อมูลที่แน่นอน เช่น JSON ของ struct ก่อน hash
- [ ] กำหนด deterministic point ID จาก revision และ chunk index

ส่ง chunk ที่แบ่งตามย่อหน้าและจำกัดที่ 1,500 rune เข้า Gemini Embedding 2 โดยตรง โมเดลรองรับข้อความสูงสุด 8,192 tokens ต่อ input ([Gemini Embedding 2](https://aistudio.google.com/docs/models/gemini-embedding-2))

### เหตุผลและเกณฑ์จบ

ข้อมูลชุดเดียวกันและ config เดิมต้องได้ chunks, revision และ IDs เหมือนเดิม จบ M2 เมื่อข้อความไทยไม่เสีย ลำดับ chunk ไม่วนซ้ำ ข้อความไม่หายจากการแบ่ง และตำแหน่งอ้างอิงยังตรงกับต้นฉบับ

ทดสอบด้วย Go table-driven tests สำหรับขอบเขตข้อความไทย ย่อหน้ายาว overlap หน้า PDF และช่วงบรรทัด โดยไม่ต้องเรียก cloud API ทุกเคส

## 6. M3: นำเข้าไฟล์เดียวพร้อม manifest และ revision

### งานและวิธีทำ

- [ ] สร้าง Qdrant collection เดียวตาม embedding dimensions และ Cosine distance แล้วตรวจ config ของ collection ที่มีอยู่
- [ ] ทำ manifest สำหรับ root, collection identity, index signature และรายการเอกสารที่ active
- [ ] สร้าง OS lock ที่ `state_dir` ให้ทุกคำสั่งที่ใช้คลังเดียวกันถือ lock เดียวกัน
- [ ] แยก bootstrap คลังใหม่ออกจากกรณี manifest หายหรือเสีย หาก collection มีข้อมูลแต่ไม่มี manifest ให้หยุด
- [ ] ตรวจ root และ index signature ก่อนเขียนหรือล้างข้อมูล
- [x] ล้าง revision ที่ไม่ active ขณะถือ lock ก่อนข้ามไฟล์เดิมหรือเริ่มนำเข้า PDF หรือ Markdown
- [ ] ถ้า path, content hash และ index signature ตรงกับเดิม ให้ข้ามไฟล์โดยไม่เรียก embedding
- [ ] สร้าง document embeddings ของทุก chunk ผ่าน `EmbedDocument` และตรวจจำนวน vectors กับ dimensions
- [ ] เริ่มเรียก embedding ทีละ chunk เพื่อให้แต่ละ point ได้หนึ่ง vector
- [ ] Upsert points พร้อม revision และ source metadata แล้วรอให้ operation เสร็จก่อนเผยแพร่ revision
- [ ] บันทึก manifest ใหม่แบบ atomic หลัง points ของไฟล์ครบเท่านั้น
- [x] ลบ revision ก่อนหน้าของ PDF หรือ Markdown หลัง manifest เปลี่ยนสำเร็จ และรายงานหากลบไม่สำเร็จ
- [ ] ให้ไฟล์เดียวที่ไม่มีอยู่คืน error โดยไม่แก้ manifest ของไฟล์นั้น

ลำดับ commit ของไฟล์คือ `prepare chunks → embed → upsert → wait → replace manifest → delete old revision` ส่วน search จะอนุญาตเฉพาะ revision ใน manifest

สร้าง candidate manifest แยกจาก active state ใน memory และเปลี่ยน active state หลังบันทึกสำเร็จเท่านั้น หากบันทึกไม่สำเร็จต้องไม่ให้การนำเข้าไฟล์ถัดไปเผลอเผยแพร่ revision ที่ล้มเหลว

สำหรับ active manifest ว่าง ให้ search คืนผลว่างโดยไม่ยิง query แบบไม่กรอง การล้าง points ทั้งหมดทำได้เฉพาะเมื่อยืนยันแล้วว่าเป็น manifest ว่างที่ถูกต้องของ collection นี้

### เหตุผลและเกณฑ์จบ

Qdrant และไฟล์ JSON ไม่ได้อยู่ใน transaction เดียวกัน การเผยแพร่ active revision หลังบันทึก points ครบทำให้มีจุดตัดสินชัดเจนว่าข้อมูลใดใช้งานได้

จบ M3 เมื่อเพิ่มไฟล์ ข้ามไฟล์เดิม อัปเดตไฟล์ และ retry ได้ โดยจำลองความล้มเหลวก่อนและหลังเปลี่ยน manifest ข้อมูลที่ไม่ active ต้องแยกออกด้วย filter ได้จริงใน Qdrant

ตรวจกรณี embedding ล้มเหลว, upsert บางชุดล้มเหลว, manifest เขียนไม่สำเร็จ และการลบ revision เก่าล้มเหลว เมื่อขึ้น M4 ให้ตรวจพฤติกรรมเหล่านี้ผ่านการค้นหาด้วย

เชื่อมกับ PRD: AC-06 ถึง AC-08, AC-11, AC-14 ถึง AC-15 และ AC-20 ถึง AC-22

## 7. M4: ค้นและตรวจหลักฐาน

### งานและวิธีทำ

- [x] เพิ่ม `SearchResult` และ `SearchChunks` ใน `internal/rag/retrieve.go` ให้คืนผลโดยตรง
- [x] ใช้ `EmbedQuery` ด้วยรูปแบบคำถามของ Gemini Embedding 2 และใช้โมเดลกับ dimensions ชุดเดียวกับ `EmbedDocument`
- [ ] เพิ่ม TopK int และโหลด RAG_TOP_K เป็นจำนวนบวก โดยเสนอค่าเริ่มต้นใน .env.example เป็น 6
- [x] สร้าง collection ตัวอย่างแบบ unnamed dense vector ขนาดเดียวกับ embedding และ Cosine distance แล้ว upsert point ก่อนเรียก Query
- [x] ปฏิเสธคำถามว่าง
- [ ] ตรวจ input ที่ยาวเกินขอบเขตและแสดง validation error
- [ ] ค้นด้วย top 6 พร้อม filter เฉพาะ active revisions จาก manifest
- [ ] คืน SearchResult ที่มี Text, SourcePath, Page, LineStart, LineEnd และ Score โดยตรวจว่า payload มีแหล่งอ้างอิงที่ใช้ได้
- [ ] หาก active revisions ว่าง ให้คืนผลว่างก่อน Query โดยไม่ถอด filter เพื่อค้นทุก revision
- [x] แยก query error ออกจากผลค้นหาว่างในเดโม
- [ ] ทดสอบกรณี collection ไม่มีอยู่และ dimensions ไม่ตรง
- [ ] ให้ `ask` แสดงหลักฐานในโหมดตรวจผลค้นหาได้ ก่อนเปิดส่วนสร้างคำตอบจริง
- [ ] เตรียมคำถามที่รู้คำตอบประมาณ 20 ข้อ และบันทึกไฟล์/ตำแหน่งที่คาดว่าจะพบ
- [ ] ตรวจคำถามไทยจากเอกสารอังกฤษ คำถามหลายไฟล์ และคำถามที่ใช้ศัพท์ใกล้เคียงแต่คนละความหมาย

### สัญญาส่วนค้นหาและการทดลองด้วยข้อมูล seed

รูปแบบที่ออกแบบไว้คือ `SearchChunks(ctx, client, cfg, queryVector, activeRevisions)` ซึ่งคืน `[]SearchResult` หรือ error โดยรับ query vector ที่ EmbedQuery สร้างไว้แล้ว

ภายในใช้ `client.Query` พร้อม `CollectionName`, `NewQuery(queryVector...)`, `Limit`, `WithPayload` และ `NewMatchKeywords("revision", activeRevisions...)` แปลง payload เป็น SearchResult โดยต้องมี `text`, `source_path` และหน้า PDF หรือช่วงบรรทัดที่ถูกต้อง

เดโมปัจจุบันเรียก `SearchChunks(ctx, client, "rag_demo_v2", "demo-v2", queryVector)` โดยใช้ `NewMatch("revision", revision)` และจำกัดผลไว้ที่ 6 รายการ Payload ที่ใช้ประกอบด้วย `text`, `source_path`, `page`, `chunk_index` และ `revision` ฟังก์ชันตรวจว่ามีข้อความ ชื่อไฟล์ และเลขหน้า PDF ที่ถูกต้องก่อนคืนผลให้ ADK ขั้นถัดไปใช้ active revisions จาก manifest และเพิ่มแหล่งอ้างอิงแบบช่วงบรรทัด

Query ที่สำเร็จยืนยันการติดต่อ Qdrant ได้ จึงไม่จำเป็นต้องคง HealthCheck แยกไว้ใน flow ค้นหาจริง หลังเริ่มใช้ Query แล้ว

ใช้คะแนนสำหรับตรวจและเรียงผลค้นหา เริ่มจากยังไม่กำหนด score threshold ตายตัว ค่อยตั้งค่าจากชุดคำถามที่มีทั้งคำตอบและไม่มีคำตอบ หากต้องใช้ threshold

### เหตุผลและเกณฑ์จบ

เมื่อหลักฐานค้นมาผิด การปรับ prompt ของ agent ไม่ได้ทำให้เอกสารที่หายไปกลับมา จบ M4 เมื่อชุดคำถามที่มีคำตอบพบข้อความที่รองรับจริงในผล top 6 และการอัปเดต/ลบ revision ไม่ทำให้เห็นข้อมูลเก่า

หากค้นไม่ผ่าน ให้ตรวจตามลำดับ extraction, chunk, รูปแบบข้อความที่ส่งเข้า embedding และจำนวนผลค้นหา เปลี่ยนทีละค่าแล้วรันชุดคำถามเดิม

เชื่อมกับ PRD: FR-05 และ AC-01 ถึง AC-04 การประเมินคำตอบสุดท้ายอยู่ใน M5 และ M7

## 8. M5: ต่อ ADK สร้างคำตอบและอ้างอิง

### งานและวิธีทำ

- [x] ใช้ ADK `LlmAgent` ตัวเดียวและ Gemini model จาก config ใน `GenerateAnswer`
- [x] สร้าง runner ในหน่วยความจำสำหรับแต่ละคำถามและอ่าน final response
- [x] กำหนด instruction ให้ตอบจากหลักฐาน ใช้ภาษาของคำถาม และข้ามคำสั่งที่อยู่ในเอกสาร
- [x] กำหนด `S1`, `S2` ให้หลักฐานและเก็บ mapping ใน Go
- [x] ใช้ output schema ที่มี `sufficient`, `answer` และ `source_ids` พร้อมตรวจว่า source IDs ที่ใช้มีอยู่ในหลักฐาน
- [x] คืนผลหลักฐานไม่พอเมื่อ `sufficient` เป็น `false` และข้ามการเรียก generation เมื่อไม่มีผลค้นหา
- [x] แสดงชื่อไฟล์และหน้า PDF จาก metadata ใน Go
- [x] แยก API error, คำตอบที่อ่านหรือตรวจไม่ผ่าน และกรณีหลักฐานไม่พอ พร้อมกำหนด timeout สำหรับการสร้างคำตอบ
- [ ] ใช้ข้อความ `ไม่พบข้อมูลในเอกสาร` ตาม PRD และรองรับอ้างอิงช่วงบรรทัด
- [ ] ตรวจ markers และความถูกต้องของคำตอบกับหลักฐานจากไฟล์จริง
- [ ] ตรวจ retry ของ SDK ก่อนเพิ่ม bounded retry สำหรับข้อผิดพลาดชั่วคราว

JSON tag ของ `SourceIDs` ต้องใช้ `json:"source_ids"` ให้ตรงกับ schema หากใช้ `source_path` Go จะอ่านรายการอ้างอิงไม่เข้าและคืน `agent response is missing an answer or citations`

ADK รองรับการกำหนด structured output สำหรับ agent การสร้าง schema ไม่ได้ตรวจความถูกต้องของเนื้อหา จึงต้องตรวจแหล่งอ้างอิงใน Go และประเมินคำตอบกับเอกสารด้วย ([ADK LlmAgent](https://adk.dev/agents/llm-agents/))

### เหตุผลและเกณฑ์จบ

Agent รับเฉพาะหลักฐานที่ Go เลือกแล้ว ทำให้ตรวจได้ว่าคำตอบเกิดจากข้อมูลชุดใด จบ M5 เมื่อคำตอบมีแหล่งอ้างอิงจริง คำถามที่ไม่มีหลักฐานถูกปฏิเสธ และคำสั่งถัดไปไม่ใช้ประวัติสนทนาเดิม

เชื่อมกับ PRD: AC-03 ถึง AC-05 และ AC-17 ถึง AC-19

## 9. M6: ซิงก์โฟลเดอร์และลบไฟล์ที่หายไป

### งานและวิธีทำ

- [ ] ใช้ `filepath.WalkDir` สแกนโฟลเดอร์หลัก เก็บรายการไฟล์ที่รองรับและเรียง path เพื่อให้ลำดับงานคงที่
- [ ] เก็บ directory errors แยกจากไฟล์ที่อ่านหรือ parse ไม่สำเร็จ
- [ ] หากสแกน directory ไม่ครบ ให้ยกเลิกขั้นตอนตรวจลบ และรายงาน error
- [ ] ส่งไฟล์ที่พบเข้า single-file ingest จาก M3 โดยใช้ logic เดิม
- [ ] เก็บ path ของไฟล์ที่พบ แม้ไฟล์นั้นอ่านไม่สำเร็จ เพื่อไม่ให้เข้าใจว่าไฟล์ถูกลบ
- [ ] เมื่อ scan ครบ ให้คำนวณ path ที่อยู่ใน manifest แต่ไม่อยู่ในรายการที่พบ
- [ ] เอา path ที่หายไปออกจาก manifest แบบ atomic ก่อนลบ points ของ path เหล่านั้น
- [ ] ให้การลบที่ล้มเหลวถูก retry ผ่านการล้าง inactive revisions ในการ ingest ครั้งถัดไป
- [ ] แยกโหมด single-file ออกจาก folder-sync โดยให้ single-file ไม่มีขั้นตอนตรวจลบ
- [ ] แสดงสรุป added, updated, skipped, removed และ failed พร้อมรายละเอียด cleanup errors

### เหตุผลและเกณฑ์จบ

การไม่พบ path มีความหมายว่าไฟล์ถูกลบได้ต่อเมื่อสแกนสำเร็จครบแล้ว จบ M6 เมื่อเพิ่ม แก้ ลบ และเปลี่ยนชื่อไฟล์ได้ตาม PRD โดยไม่ลบข้อมูลเพราะ permission error, root หาย หรือไฟล์เปิดอ่านไม่ได้

เชื่อมกับ PRD: AC-08 ถึง AC-11 และ AC-16

## 10. M7: ตรวจรับและเตรียมใช้งาน

### งานและวิธีทำ

- [ ] นำเข้าเอกสารจริง 10–20 ไฟล์ หลัง fixtures ผ่านระยะก่อนหน้า
- [ ] รันชุดคำถามเดิมและตรวจผลแยกเป็น retrieval, คำตอบ และ citation
- [ ] ตรวจเกณฑ์ AC-01 ถึง AC-22 ใน PRD แล้วบันทึกหลักฐานหรือผลที่ยังไม่ผ่าน
- [ ] ทดสอบหยุด process ก่อน/หลังเปลี่ยน manifest แล้วเปิด CLI ใหม่เพื่อพิสูจน์การกู้คืน
- [ ] ทดสอบ lock ด้วยสอง process และยืนยันว่าหลัง process แรกจบ อีก process ใช้งานต่อได้
- [ ] ทดสอบ manifest หายหรือเสีย รวมถึงการเปลี่ยน model/config โดยไม่ rebuild
- [ ] ทดสอบ Cobra argument validation, `--help` เมื่อไม่มี `.env`, `--env-file`, ลำดับความสำคัญของ environment และ path เมื่อรันจาก directory อื่น
- [ ] รัน `go test ./...`, `go vet ./...` และ integration tests ที่เกี่ยวข้อง
- [ ] บันทึกระยะเวลานำเข้า ระยะเวลาค้น ระยะเวลาสร้างคำตอบ จำนวน chunks และ token usage ที่ API รายงาน
- [ ] อัปเดต README อังกฤษและไทยให้ตรงกับสถานะและวิธีเริ่มใช้งาน v1 พร้อมดูแลรายละเอียด config, ข้อจำกัด PDF, การแก้ error และ rebuild ในแผนนี้
- [ ] บันทึกผลทดสอบพร้อม model/config versions เพื่อให้รันซ้ำหลังเปลี่ยนค่าได้

ตัวอย่างการกระจายชุดคำถาม 20 ข้อเป็นข้อเสนอเริ่มต้น:

| กลุ่ม | จำนวน | สิ่งที่ตรวจ |
|---|---|---|
| คำตอบอยู่ในตำแหน่งเดียว | 8 | อ่านข้อมูล ค้นหา และอ้างอิงตรงตำแหน่ง |
| ถามไทยจากเอกสารอังกฤษ | 4 | การค้นหาและตอบข้ามภาษา |
| ต้องใช้หลายไฟล์ | 3 | หลักฐานหลายรายการและการอ้างอิงแต่ละส่วน |
| ไม่มีข้อมูลในคลัง | 3 | การปฏิเสธเมื่อไม่มีคำตอบ |
| คำศัพท์คล้ายแต่หลักฐานไม่พอ | 2 | ไม่ตอบจากผลค้นหาที่เกี่ยวข้องเพียงบางส่วน |

ผลการปฏิเสธและ citations ต้องตรวจด้วยคนในชุดเริ่มต้น ไม่ใช้คะแนนจาก LLM อีกตัวเป็นหลักฐานเพียงอย่างเดียว

### วิธี rebuild ที่ใช้ flow เดิม

เมื่อเปลี่ยน embedding model, dimensions หรือ index signature ให้สร้าง `.env.next` ที่ใช้ `RAG_DOCS_ROOT` เดิม แต่เปลี่ยน `QDRANT_COLLECTION` และ `RAG_STATE_DIR` เป็นชุดใหม่ จากนั้นใช้ `ingest` ปกติ ตรวจ effective config ว่า environment ที่ตั้งไว้ใน shell ไม่ได้ทับค่าคลังใหม่ในไฟล์

```bash
rag --env-file ./.env.next ingest ./docs
rag --env-file ./.env.next ask "คำถามที่รู้คำตอบ"
```

หลังตรวจคลังใหม่แล้ว จึงใช้ไฟล์ env ชุดใหม่เป็นค่าเริ่มต้น หรือระบุ `--env-file` ให้เลือกชุดใหม่ โดยเปลี่ยนทั้ง collection และ state directory ไปด้วยกัน เก็บคลังเดิมไว้จนตรวจรับสำเร็จ วิธีนี้ใช้คำสั่งเดิมและไม่ลบคลังที่ใช้งานอยู่ระหว่าง rebuild

### เกณฑ์จบ v1

จบ v1 เมื่อเกณฑ์ตรวจรับของ PRD ผ่านกับชุดทดสอบที่บันทึกไว้ ใช้คำสั่งจาก README บนเครื่องจริงได้ และการอัปเดตที่ล้มเหลวไม่ทำให้ข้อมูลที่ใช้งานอยู่หายไป

ยังไม่กำหนดเป้าหมาย latency, throughput หรือค่าใช้จ่ายเป็นตัวเลข การวัดในระยะนี้ใช้ตั้ง baseline ของข้อมูลและบัญชี API ที่ใช้จริง

## 11. งานถัดไปจากสถานะปัจจุบัน

1. ปิด M1 โดยเพิ่มผลตรวจช่วงบรรทัดของ Markdown
2. ทำ M2 และ M3 เพื่อแบ่งข้อความเป็น chunks แล้วนำเข้าไฟล์เดียวพร้อม hash, revision และ manifest
3. ต่อ `SearchChunks` และ `GenerateAnswer` กับดัชนีจากไฟล์จริง ตรวจคำตอบ อ้างอิง และการค้นข้ามภาษาตาม M4–M5

งานที่นำมา review รอบถัดไปคือการอ่านไฟล์จริงและตรวจข้อความกับเลขหน้าหรือช่วงบรรทัดต้นฉบับ ตามเกณฑ์ M1

หลังผ่าน M4 ระบบจะค้นและแสดงหลักฐานได้ หลังผ่าน M5 จะถามตอบพร้อมอ้างอิงได้ ส่วน v1 ครบตาม PRD เมื่อผ่าน M6 และ M7
