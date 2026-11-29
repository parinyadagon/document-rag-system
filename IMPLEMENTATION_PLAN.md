# แผน implement Document RAG System v1

- วันที่: 26 พฤศจิกายน 2026
- อัปเดตล่าสุด: 29 พฤศจิกายน 2026
- อ้างอิง: [PRD](PRD.md)
- สถานะ: แผนงานสำหรับผู้ใช้ implement เอง เกณฑ์จบแต่ละระยะต้องยืนยันด้วยผลทดสอบจริง

แผนนี้ครอบคลุม Document RAG System v1 ซึ่งเริ่มใช้งานผ่าน CLI โดยแยกส่วนค้นหาและสร้างคำตอบให้ต่อยอดเป็น API และ UI ได้ในภายหลัง

## 1. ลำดับงาน

ใช้ M0 ถึง M7 เป็นลำดับส่งมอบหลัก การทดลองค้นหาของ M4 ด้วยข้อมูล seed ทำล่วงหน้าได้ แต่ยังไม่ถือว่า ingestion, manifest และ retrieval ของเอกสารจริงผ่านเกณฑ์ M1–M4

| ระยะ | ทำอะไร | ใช้วิธีไหน | เพราะอะไร |
|---|---|---|---|
| M0 | เตรียมโปรเจกต์และตรวจเครื่องมือ | Go module เดียว, Cobra CLI, config จาก `.env`, Qdrant Docker และทดสอบ API ด้วย input สั้น | พบปัญหา SDK, โมเดล และเครื่องมือก่อนต่อ flow ทั้งระบบ |
| M1 | อ่านเอกสารพร้อมตำแหน่ง | อ่าน Markdown/TXT ด้วย Go และ PDF ด้วย Poppler `pdftotext` | ตำแหน่งอ้างอิงต้องถูกตั้งแต่ขั้นอ่าน |
| M2 | แบ่ง chunk และกำหนดข้อมูลร่วม | แบ่งตามย่อหน้า จำกัดด้วย Unicode characters และตรวจ tokens | รักษาเนื้อหาที่เกี่ยวข้องกันและรองรับภาษาไทย |
| M3 | นำเข้าไฟล์เดียวอย่างครบวงจร | Hash, revision, Qdrant และ manifest ที่บันทึกแบบ atomic | รองรับ retry และรักษาข้อมูลเดิมเมื่ออัปเดตล้มเหลว |
| M4 | ค้นและแสดงหลักฐาน | Query embedding, top 6 และ filter active revisions | ตรวจคุณภาพค้นหาได้แยกจากคุณภาพคำตอบ |
| M5 | ต่อ ADK สร้างคำตอบ | Agent ตัวเดียว, session ชั่วคราว และ structured output | ควบคุมแหล่งข้อมูลและตรวจอ้างอิงก่อนแสดงผล |
| M6 | ซิงก์โฟลเดอร์ | สแกนให้ครบ แล้วเปรียบเทียบรายการไฟล์กับ manifest | ป้องกันการลบข้อมูลเพราะอ่านโฟลเดอร์ไม่สำเร็จ |
| M7 | ตรวจรับและเตรียมใช้จริง | ชุดคำถามที่รู้คำตอบ กรณีล้มเหลว และคู่มือ rebuild | พิสูจน์พฤติกรรมตาม PRD และทำให้ดูแลเองได้ |

การทดสอบใน M0 เป็นเพียงการตรวจว่า dependencies และ API ใช้งานร่วมกันได้ ส่วน flow สร้างคำตอบจริงเริ่มใน M5

### 1.1 ความคืบหน้าจาก repository

ตรวจเมื่อ 29 พฤศจิกายน 2026:

| ส่วน | มีแล้ว | ยังต้องทำ |
|---|---|---|
| CLI | แยก `main.go`, `root.go`, `ingest.go`, `ask.go` และส่ง `*config.Config` ให้ commands | Unit tests ของ arguments และ config |
| Config | Package `internal/config` อ่าน config 7 ค่าและตรวจ port, dimensions, API key, embedding model | การ resolve paths, ตรวจขอบเขต root และเพิ่ม fields ตามระยะที่ใช้ |
| Qdrant | `compose.yml`, `NewQdrantClient`, HealthCheck และ `TestQdrantConnection` | สร้าง collection, upsert, Query และยืนยันผลทดสอบบริการจริง |
| Gemini | `NewGeminiClient`, `EmbedDocument` และ `TestGeminiEmbedding` | `EmbedQuery`, query tests และ token counting |
| `ask` | รับคำถามและสร้าง vector ได้ตามโค้ดที่มี | ปัจจุบันยังเรียก `EmbedDocument` ต้องเปลี่ยนเป็น `EmbedQuery` ก่อนทดสอบ retrieval |
| Retrieval | ออกแบบ `SearchChunks`, `SearchResult` และ revision filter แล้ว | ยังไม่มี `retrieve.go` หรือ `TopK` ใน config |
| เอกสารและคำตอบ | มีแบบระบบใน PRD | Extraction, chunking, manifest, sync และ ADK ยังไม่ implement |

ผลตรวจในรอบอัปเดตเอกสาร:

- `go test -tags=integration -run '^$' ./...` ผ่าน เป็นการ compile โค้ดและ tests โดยไม่รัน test cases
- Help ของ root, `ingest` และ `ask` ผ่าน รวมถึง `ask --help` เมื่อระบุไฟล์ env ที่ไม่มีอยู่
- `docker compose --env-file .env.example -f compose.yml config --quiet` ผ่าน โดยใช้ไฟล์ตัวอย่างที่ไม่มี credential จริง
- ไม่ได้รัน HealthCheck, embedding หรือ integration tests กับบริการจริงในรอบนี้ จึงยังไม่ทำเครื่องหมายว่าผ่านเกณฑ์ M0 ทั้งระยะ

เวอร์ชันที่พบจากไฟล์และ Go toolchain:

| ส่วน | เวอร์ชัน |
|---|---|
| Go toolchain และ `go.mod` | 1.27.1 |
| Cobra | v1.10.2 |
| godotenv | v1.5.1 |
| Qdrant Go client | v1.20.3 |
| Google GenAI SDK | v1.79.1 |
| Qdrant image ใน Compose | v1.20.2 |

ADK และ Poppler ยังไม่มีผลตรวจความพร้อมในรอบนี้ ตารางนี้ไม่ใช่ผลยืนยันเวอร์ชันของ service ที่กำลังรัน

## 2. รูปแบบโค้ดและเครื่องมือ

### 2.1 โครงสร้างที่เสนอ

ตารางแยกไฟล์ที่มีแล้วกับไฟล์ที่ต้องเพิ่มตามระยะ:

| ตำแหน่ง | หน้าที่ | สถานะ |
|---|---|---|
| `cmd/rag/main.go` | เรียก Execute, แสดง error และกำหนด exit code | มีแล้ว |
| `cmd/rag/root.go` | ประกอบ commands, persistent flag และโหลด config ก่อน RunE | มีแล้ว |
| `cmd/rag/ingest.go` | รับ path และเรียก flow นำเข้า | ปัจจุบันเป็นการตรวจ Qdrant และ embedding ข้อความทดสอบ |
| `cmd/rag/ask.go` | รับคำถามและเรียก flow ค้นหา/สร้างคำตอบ | ปัจจุบันยังเรียก EmbedDocument และคืน error ว่ายังไม่ implement |
| `internal/config/config.go` | โหลด `.env` เป็น Config struct | มีแบบง่ายแล้ว ยังไม่ resolve paths |
| `internal/rag/gemini.go` | Gemini client และ embeddings | มี NewGeminiClient/EmbedDocument ส่วน EmbedQuery และ CountTokens ยังต้องเพิ่ม |
| `internal/rag/qdrant.go` | Qdrant client และ point operations | มีเฉพาะ NewQdrantClient |
| `internal/rag/qdrant_test.go` | Integration test ของ HealthCheck | มีแล้ว ใช้ build tag integration |
| `internal/rag/gemini_integration_test.go` | Integration test ของ document embeddings ไทย/อังกฤษ | มีแล้ว ใช้ build tag integration |
| `internal/rag/types.go` | ข้อมูลเอกสาร chunk และคำตอบเมื่อจำเป็นต้องใช้ร่วมกัน | ตามแผน M1–M5 |
| `internal/rag/extract.go` | อ่าน PDF, Markdown และ TXT | ตามแผน M1 |
| `internal/rag/chunk.go` | แบ่งข้อความและคงตำแหน่งต้นฉบับ | ตามแผน M2 |
| `internal/rag/manifest.go` | โหลด บันทึก และตรวจ manifest | ตามแผน M3 |
| `internal/rag/ingest.go` | นำเข้าไฟล์และซิงก์โฟลเดอร์ | ตามแผน M3/M6 |
| `internal/rag/retrieve.go` | SearchResult และ SearchChunks | ตัวอย่างออกแบบแล้ว ยังไม่มีไฟล์ |
| `internal/rag/answer.go` | เรียก ADK และตรวจคำตอบ | ตามแผน M5 |
| `testdata/` | ไฟล์ตัวอย่างและคำถามที่รู้คำตอบ | ตามแผน |
| `compose.yml` | Qdrant พร้อม named volume และ ports ที่ localhost | มีแล้ว |
| `.env.example` | Config 7 ค่าที่ loader ปัจจุบันอ่าน | มีแล้ว |

ใช้ `package main` ร่วมกันใน `cmd/rag` แยก config ไว้ใน `internal/config` และเก็บการเชื่อมบริการกับงาน RAG ใน `internal/rag` สร้างไฟล์เพิ่มเมื่อถึงระยะที่ใช้

ใช้ struct และ function ตรง ๆ โดยแยก Retrieve กับ Answer ออกจากการพิมพ์ CLI หากต้องจำลองความล้มเหลว ให้ inject function หรือ interface ขนาดเล็กเฉพาะจุดที่เรียกบริการภายนอก

### 2.2 เครื่องมือที่เลือก

| งาน | วิธีเริ่มต้น | เหตุผล |
|---|---|---|
| CLI | `github.com/spf13/cobra` | ใช้ subcommands, argument validation, persistent flags และ help ตามเครื่องมือที่ผู้ใช้เลือก |
| Config | Package `internal/config` ใช้ `.env` ผ่าน `github.com/joho/godotenv` แล้วอ่านด้วย `os.Getenv` | ใช้ loader แบบง่ายตามที่ผู้ใช้เลือก แปลงชนิดและตรวจค่าที่ต้องใช้ |
| API key | `GEMINI_API_KEY` จาก environment และส่งให้ SDK อย่างชัดเจน | ใช้ credential เดียวกันได้ทั้ง embedding client และ ADK |
| Embedding | Official SDK `google.golang.org/genai` | เรียก API และกำหนด task type โดยตรง |
| Answer agent | ADK Go `google.golang.org/adk/v2` | ใช้ ADK ตามขอบเขตที่ตกลง และกำหนด output schema ได้ |
| Vector database | Official Qdrant Go client | ใช้ payload filter และ point operations โดยตรง |
| PDF | เรียก Poppler `pdftotext` ผ่าน `exec.CommandContext` | ใช้ตัวอ่าน PDF ที่มีอยู่และเก็บ page breaks ได้ |
| Hash | `crypto/sha256` | ตรวจเนื้อหาที่เปลี่ยนได้โดยไม่พึ่งเวลาแก้ไขไฟล์ |
| Point ID | Deterministic UUID เช่นใช้ `github.com/google/uuid` | Upsert ซ้ำเป็น point เดิม และไม่ต้องเขียนรูปแบบ UUID เอง |
| Lock | OS file lock เช่น `github.com/gofrs/flock` | รองรับการกัน process ซ้อนและมี implementation สำหรับ Windows |
| Atomic manifest | Atomic writer ที่รองรับ Windows เช่น `github.com/natefinch/atomic` | รักษา manifest เดิมเมื่อเขียนใหม่ไม่สำเร็จ |
| Tests | Go `testing` และ integration tests กับ Qdrant | ตรวจ logic ในเครื่องได้ และพิสูจน์ filter/updates กับฐานข้อมูลจริง |

เครื่องมือ PDF และ packages สำหรับ lock/atomic write เป็นข้อเสนอสำหรับ implement ต้องทดสอบกับ Windows และไฟล์จริงก่อนยึดเป็น dependency ถาวร

Cobra และ `.env` เป็นข้อกำหนดที่ผู้ใช้เลือกแล้ว ใช้ `godotenv.Load` กับไฟล์ที่เลือกเพียงไฟล์เดียว โดย environment ที่มีอยู่แล้วมีลำดับความสำคัญสูงกว่าค่าในไฟล์ ([Cobra](https://github.com/spf13/cobra), [godotenv](https://github.com/joho/godotenv))

Manifest ยังคงเป็น JSON ตาม PRD เพราะเป็นสถานะดัชนีที่ระบบบันทึก ไม่ใช่ไฟล์ config ของผู้ใช้

เอกสาร ADK ปัจจุบันระบุ Go 1.26.10 ขึ้นไปสำหรับ ADK Go v2 ตรวจเวอร์ชันใน `go.mod` ของ SDK ที่เลือกและ pin dependencies เมื่อเริ่มงาน อย่าใช้ตัวอย่าง import ของ ADK v1 ปนกับ v2 ([ADK Go quickstart](https://adk.dev/get-started/go/))

Go ระบุว่า `os.Rename` ไม่รับประกัน atomic บนระบบที่ไม่ใช่ Unix จึงต้องตรวจวิธีแทนที่ไฟล์บน Windows โดยเฉพาะ ([Go os.Rename](https://pkg.go.dev/os#Rename), [atomic writer](https://github.com/natefinch/atomic), [Windows file lock](https://github.com/gofrs/flock/blob/main/flock_windows.go))

## 3. M0: เตรียมโปรเจกต์และตรวจ dependencies

### งานและวิธีทำ

เครื่องหมายเสร็จด้านล่างหมายถึงพบ implementation หรือผลตรวจที่ระบุแล้ว ส่วนการยืนยันบริการจริงยังเป็นงานแยกและไม่ถือว่าผ่าน M0 ทั้งระยะ

- [x] สร้าง Go module และ Cobra root command พร้อม subcommands `ingest` และ `ask` โดยใช้ `RunE` และ argument validation
- [x] เพิ่ม persistent flag `--env-file` ค่าเริ่มต้น `.env` และโหลดค่าผ่าน `PersistentPreRunE` ก่อนสร้าง clients ของคำสั่งที่ทำงานจริง
- [x] ให้ `--help` แสดงได้โดยไม่ต้องมี `.env`, API key หรือการเชื่อมต่อ Qdrant
- [x] โหลดไฟล์ `.env` ที่เลือกด้วย `godotenv.Load` หากไฟล์หายหรืออ่านไม่ได้ ให้แจ้ง error พร้อม path ของไฟล์
- [x] ใช้ `internal/config.Config` อ่าน environment ที่ตั้งไว้แล้วก่อนค่าจาก `.env` โดย loader แบบง่ายยังไม่มี fallback defaults ของค่าบริการ
- [x] เพิ่ม fields สำหรับ API key, docs root, Qdrant host/port/collection และ embedding model/dimensions รวม 7 ค่า
- [ ] ตรวจ config ให้ครบก่อนสร้าง clients ปัจจุบันตรวจ port, dimensions, API key และ embedding model ใน loader ส่วน docs root ตรวจใน handlers และ host/collection ยังไม่ได้ตรวจค่าว่าง
- [ ] Resolve relative paths ของ docs root, state directory และ executable paths ที่ระบุเป็น path เทียบกับ directory ของไฟล์ `.env` แล้วเก็บ root ที่ resolve แล้วใน manifest ชื่อ executable เปล่าให้ค้นผ่าน PATH
- [x] สร้าง `compose.yml` สำหรับ Qdrant พร้อม named volume บน Windows และ bind ports 6333/6334 เฉพาะ localhost รูปแบบ Compose ผ่านการตรวจแล้ว
- [x] สร้าง NewQdrantClient จาก config, เรียก HealthCheck ใน CLI และเพิ่ม integration test
- [ ] ยืนยัน TestQdrantConnection กับ service จริง รวมกรณีติดต่อไม่ได้
- [ ] ตรวจว่ารัน `pdftotext` และ `pdfinfo` ได้จาก CLI โดยให้ config ระบุ executable path ได้
- [x] สร้าง NewGeminiClient และ EmbedDocument ด้วย RETRIEVAL_DOCUMENT พร้อม integration test ข้อความไทย/อังกฤษ
- [ ] ยืนยัน TestGeminiEmbedding กับ Gemini จริงและบันทึกผล
- [ ] เพิ่ม EmbedQuery ด้วย RETRIEVAL_QUERY แล้วเปลี่ยน ask.go ให้เรียกแทน EmbedDocument พร้อมทดสอบคำถามสั้น ๆ
- [ ] ทดสอบการนับ tokens ของ embedding model ที่เลือก ก่อนกำหนด input budget สำหรับเอกสารจริง
- [ ] ทดสอบ ADK เรียก generation model ที่ตั้งไว้และคืน JSON ตาม schema ได้ ด้วยหลักฐานสั้นที่กำหนดเอง
- [x] บันทึก Go version, dependency versions และ Qdrant image tag ที่พบใน repository ตามตารางส่วน 1.1
- [ ] ตรวจและบันทึก Poppler version กับเวอร์ชัน service ที่เรียกจริง
- [x] เพิ่ม `.env.example` และ `.gitignore` สำหรับไฟล์ env ที่ใช้งานจริง, state และ build output โดยเก็บ `.env.example` ใน repository ได้

ใช้ค่าโมเดลเริ่มต้นใน PRD ก่อน หากบัญชีเรียกโมเดลไม่ได้ ให้เลือกโมเดลที่รองรับและบันทึกค่าก่อนสร้างดัชนีจริง การเปลี่ยน embedding model ภายหลังต้อง rebuild

ตัวอย่างการใช้ `.env` ค่าเริ่มต้น และการเลือกไฟล์ env อย่างชัดเจนเมื่อต้องรันจาก working directory อื่น:

```bash
rag ingest ./docs/setup.pdf
rag ask "ตั้งค่า timeout อย่างไร?"
rag --env-file C:/path/to/project/.env ask "ตั้งค่า timeout อย่างไร?"
```

ค่าที่มีใน `.env.example` และ loader ปัจจุบัน:

```dotenv
GEMINI_API_KEY=your_api_key
RAG_DOCS_ROOT=./docs
QDRANT_HOST=127.0.0.1
QDRANT_GRPC_PORT=6334
QDRANT_COLLECTION=rag_docs
GEMINI_EMBEDDING_MODEL=gemini-embedding-001
GEMINI_EMBEDDING_DIMENSIONS=3072
```

ค่าที่ต้องเพิ่มเมื่อถึงส่วนที่ใช้:

| ตัวแปร | ใช้ทำอะไร | ระยะ |
|---|---|---|
| `RAG_TOP_K=6` | จำนวนผลค้นหา พร้อม field `TopK int` และการตรวจค่าบวกใน config.Load | M4 |
| `RAG_CHUNK_SIZE=1500`, `RAG_CHUNK_OVERLAP=200` | เป้าหมายขนาด chunk และ overlap | M2 |
| `PDFTOTEXT_PATH=pdftotext`, `PDFINFO_PATH=pdfinfo` | ตำแหน่งเครื่องมือ PDF | M1 |
| `RAG_STATE_DIR=./.rag` | ที่เก็บ manifest และ lock | M3 |
| `GEMINI_GENERATION_MODEL` | โมเดลสร้างคำตอบที่เลือกและทดสอบแล้ว | M0 ช่วง ADK/M5 |

หากไม่ระบุ `--env-file` จะโหลด `.env` ใน working directory ปัจจุบัน Loader ปัจจุบันยังเก็บ docs root เป็นข้อความตาม env การ resolve paths เทียบกับไฟล์ env และการตรวจว่า positional path อยู่ใน docs root ยังต้องทำเพิ่ม

Loader ตรวจว่า API key และชื่อ embedding model มีค่า, gRPC port เป็นจำนวนเต็มช่วง 1–65535 และ embedding dimensions เป็นจำนวนเต็มช่วง 128–3072 ส่วน `ingest` และ `ask` ตรวจว่า `RAG_DOCS_ROOT` มีค่าก่อนเรียกบริการ

### Smoke tests

หลังตั้งค่า `.env` และเปิด Qdrant ตาม README ให้รันคำสั่งจากโฟลเดอร์โปรเจกต์ ตรวจ Qdrant REST API ได้ที่พอร์ต 6333 และ Go client ใช้ gRPC ที่พอร์ต 6334 [Qdrant dashboard](http://127.0.0.1:6333/dashboard)

```powershell
go run ./cmd/rag ingest ./docs
go run ./cmd/rag ask "ค่า timeout เริ่มต้นเท่าไร?"
```

ทั้งสองคำสั่งเรียก HealthCheck ก่อนสร้าง embedding โดย `ingest` ใช้ข้อความตัวอย่างในโค้ด และ `ask` ใช้คำถามที่ส่งเข้ามา ทั้งคู่ยังเรียก `EmbedDocument` และหลังแสดงขนาด vector จะคืน `ingest is not implemented yet` หรือ `ask is not implemented yet` ด้วย exit code `1` ตามลำดับ ส่วนการอ่านไฟล์ การสร้าง collection และการค้นหาจะเพิ่มตามระยะ M1–M4

ใช้คำสั่งแรกเพื่อ compile โค้ดและ integration tests จากนั้นเรียก test ที่ตรงกับบริการที่ต้องการตรวจ

```powershell
go test -tags=integration -run '^$' ./...
go test -tags=integration -run '^TestQdrantConnection$' -count=1 -v ./internal/rag
go test -tags=integration -run '^TestGeminiEmbedding$' -count=1 -v ./internal/rag
```

ทั้งสอง tests ใช้ build tag `integration` และโหลด `../../.env` จาก directory ของ package `TestQdrantConnection` เรียก gRPC HealthCheck ส่วน `TestGeminiEmbedding` สร้าง document embeddings จากข้อความไทยและอังกฤษ

### เหตุผลและเกณฑ์จบ

จบ M0 เมื่อเครื่องมือและ clients ติดต่อได้จริง ข้อผิดพลาดจาก config หรือ credential ต้องอ่านเข้าใจได้ และยังไม่มีการนำเข้าเอกสารจริงทั้งคลัง

Qdrant แนะนำ persistent storage สำหรับการรันในเครื่อง และระบุการใช้ named volume บน Windows ([Qdrant quickstart](https://qdrant.tech/documentation/quickstart/))

## 4. M1: อ่านเอกสารพร้อมแหล่งอ้างอิง

### งานและวิธีทำ

- [ ] เตรียม fixtures ที่มีไทยและอังกฤษ ครบ PDF, Markdown และ TXT รวมไฟล์เสีย PDF สแกน และ PDF ที่มีหน้าว่าง
- [ ] อ่านเนื้อหาไฟล์เป็น snapshot เดียว แล้วใช้ bytes ชุดเดียวกันสำหรับ hash และ extraction
- [ ] สำหรับ Markdown/TXT ให้ตรวจ UTF-8 และรักษาบรรทัดต้นฉบับ เริ่มนับจาก 1
- [ ] อ่าน Markdown เป็นข้อความพร้อมหัวข้อก่อน ยังไม่ต้องสร้าง HTML หรือทำ AST parser เต็มรูปแบบ
- [ ] สำหรับ PDF ให้เขียน snapshot ลง temporary PDF แล้วเรียก `pdftotext -enc UTF-8 -eol unix <snapshot.pdf> -`
- [ ] เรียก process ด้วย argument list โดยตรงผ่าน `exec.CommandContext` พร้อม timeout และแยก stderr ออกจากข้อความเอกสาร
- [ ] แยกหน้าจาก form-feed และเทียบจำนวนหน้ากับ `pdfinfo` โดยไม่นับ separator ท้ายไฟล์เป็นหน้าพิเศษ
- [ ] เก็บหน้าเปล่าไว้ในลำดับหน้า แม้ไม่สร้าง chunk จากหน้านั้น เพื่อไม่ให้เลขหน้าถัดไปเลื่อน
- [ ] คืนข้อมูลในรูปแบบ `TextBlock` ที่มีข้อความ, source path และ location
- [ ] เพิ่ม diagnostic output ให้ตรวจข้อความกับต้นฉบับได้ โดยยังไม่เปิดการอัปเดตคลังในโหมดตรวจนี้

`pdftotext` รองรับ UTF-8, stdout และ page breaks เริ่มด้วย reading order ปกติ แล้วตรวจว่าข้อความไทยและชื่อค่าตั้งค่าออกมาถูกต้องกับไฟล์จริง ([คู่มือ Poppler ใน source mirror](https://skia.googlesource.com/third_party/poppler/+/master/utils/pdftotext.1))

การดึงข้อความออกมาได้ไม่ได้ยืนยันว่าอักขระถูกต้อง ให้เปิดเทียบหน้า PDF โดยตรง หากลำดับข้อความหรือภาษาไทยเสีย ให้แก้ตัวอ่านก่อนต่อ embedding

### เหตุผลและเกณฑ์จบ

เลขหน้าและบรรทัดเป็นข้อมูลต้นทางที่สร้างใหม่จากคำตอบของโมเดลไม่ได้ จบ M1 เมื่อข้อความทุก fixture ที่รองรับย้อนกลับไปยังหน้า/บรรทัดที่ถูกต้องได้ และไฟล์ที่อ่านไม่ได้รายงานสาเหตุชัดเจน

เชื่อมกับ PRD: FR-02, FR-07 และ AC-12 ถึง AC-13 ส่วน AC-01, AC-03 และ AC-04 จะตรวจครบหลังต่อค้นหาและคำตอบ

## 5. M2: แบ่ง chunk และกำหนดข้อมูลร่วม

### งานและวิธีทำ

- [ ] กำหนด struct สำหรับ `Location`, `TextBlock`, `Chunk`, `Evidence`, `Answer` และข้อมูล manifest ตามที่ใช้งานจริง
- [ ] แบ่งตามย่อหน้าก่อน แล้วแบ่งย่อยเมื่อเกินเป้าหมายประมาณ 1,500 Unicode characters
- [ ] ใช้ rune boundaries เมื่อจำเป็นต้องตัดข้อความ ไม่ตัดตาม byte หรือจำนวนคำที่คั่นด้วยช่องว่าง
- [ ] ใช้ overlap ประมาณ 200 characters และบังคับให้ตำแหน่งเริ่ม chunk ถัดไปเดินหน้าเสมอ
- [ ] จำกัด PDF chunks ให้อยู่หน้าเดียวกัน ส่วน Markdown/TXT เก็บตำแหน่งช่วงต้นฉบับก่อนปรับช่องว่าง
- [ ] เรียกการนับ tokens สำหรับ input ที่จะส่งจริง ตั้ง budget เริ่มต้นเผื่อไว้ เช่น 1,800 tokens แล้วแบ่งย่อยเพิ่มเมื่อเกิน
- [ ] ตรวจ token counting ของ embedding model ใน M0 ก่อนใช้งาน อย่าถือว่าจำนวน characters หรือ tokenizer ของ generation model เป็นค่าที่ตรงกัน
- [ ] รวมเวอร์ชันตัวอ่าน กติกา chunk, task type, embedding model และ dimensions ไว้ใน `index_signature`
- [ ] กำหนด revision จาก path, content hash และ index signature ด้วยรูปแบบข้อมูลที่แน่นอน เช่น JSON ของ struct ก่อน hash
- [ ] กำหนด deterministic point ID จาก revision และ chunk index

ค่า budget 1,800 เป็นค่าที่เสนอให้เริ่มทดลอง ไม่ใช่ข้อจำกัดของ API เอกสาร Gemini ระบุ input limit ของ `gemini-embedding-001` ที่ 2,048 tokens และแยก task type สำหรับเอกสารกับคำถาม ([Gemini embeddings](https://aistudio.google.com/docs/embeddings))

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
- [ ] ล้าง revision ที่ไม่ active ขณะถือ lock ก่อนเริ่ม staging ของการรันครั้งใหม่
- [ ] ถ้า path, content hash และ index signature ตรงกับเดิม ให้ข้ามไฟล์โดยไม่เรียก embedding
- [ ] สร้าง document embeddings ของทุก chunk โดยใช้ `RETRIEVAL_DOCUMENT` และตรวจจำนวน vectors กับ dimensions
- [ ] เริ่มส่ง embeddings เป็นชุดเล็กตาม request limits ที่ตรวจใน M0 และทำงานทีละชุด
- [ ] Upsert points พร้อม revision และ source metadata แล้วรอให้ operation เสร็จก่อนเผยแพร่ revision
- [ ] บันทึก manifest ใหม่แบบ atomic หลัง points ของไฟล์ครบเท่านั้น
- [ ] ลบ revision เก่าหลัง manifest เปลี่ยนสำเร็จ และรายงานหากล้างข้อมูลไม่สำเร็จ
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

- [ ] เพิ่ม SearchResult และ SearchChunks ใน internal/rag/retrieve.go โดยไม่พิมพ์ output ภายในฟังก์ชัน
- [ ] เพิ่ม EmbedQuery ใน internal/rag/gemini.go โดยใช้ RETRIEVAL_QUERY และ model/dimensions ชุดเดียวกับ EmbedDocument แล้วแก้ ask.go ให้เรียก helper นี้
- [ ] เพิ่ม TopK int และโหลด RAG_TOP_K เป็นจำนวนบวก โดยเสนอค่าเริ่มต้นใน .env.example เป็น 6
- [ ] สร้าง collection แบบ unnamed dense vector ขนาดเดียวกับ embedding และ Cosine distance แล้ว upsert points ทดสอบก่อนเรียก Query
- [ ] ตรวจคำถามว่างและ input ที่ยาวเกินขอบเขต แสดง validation error แทนการตัดคำถามเงียบ ๆ
- [ ] ค้นด้วย top 6 พร้อม filter เฉพาะ active revisions จาก manifest
- [ ] คืน SearchResult ที่มี Text, SourcePath, Page, LineStart, LineEnd และ Score โดยตรวจว่า payload มีแหล่งอ้างอิงที่ใช้ได้
- [ ] หาก active revisions ว่าง ให้คืนผลว่างก่อน Query โดยไม่ถอด filter เพื่อค้นทุก revision
- [ ] แยก query error เช่น collection ไม่มีอยู่หรือ dimensions ไม่ตรง ออกจากผลค้นหาว่าง
- [ ] ให้ `ask` แสดงหลักฐานในโหมดตรวจผลค้นหาได้ ก่อนเปิดส่วนสร้างคำตอบจริง
- [ ] เตรียมคำถามที่รู้คำตอบประมาณ 20 ข้อ และบันทึกไฟล์/ตำแหน่งที่คาดว่าจะพบ
- [ ] ตรวจคำถามไทยจากเอกสารอังกฤษ คำถามหลายไฟล์ และคำถามที่ใช้ศัพท์ใกล้เคียงแต่คนละความหมาย

### สัญญาส่วนค้นหาและการทดลองด้วยข้อมูล seed

รูปแบบที่ออกแบบไว้คือ `SearchChunks(ctx, client, cfg, queryVector, activeRevisions)` ซึ่งคืน `[]SearchResult` หรือ error โดยรับ query vector ที่ EmbedQuery สร้างไว้แล้ว

ภายในใช้ `client.Query` พร้อม `CollectionName`, `NewQuery(queryVector...)`, `Limit`, `WithPayload` และ `NewMatchKeywords("revision", activeRevisions...)` แปลง payload เป็น SearchResult โดยต้องมี `text`, `source_path` และหน้า PDF หรือช่วงบรรทัดที่ถูกต้อง

ลำดับทดลองก่อนมี ingestion เต็มรูปแบบ:

1. สร้าง collection ทดสอบ โดยใช้ model/dimensions ชุดเดียวกับ config และ Cosine distance
2. เรียก EmbedDocument กับข้อความสั้น แล้ว upsert vector พร้อม payload ที่มี `text`, `source_path`, ตำแหน่ง และ `revision: "demo-v1"`
3. เรียก EmbedQuery กับคำถามจริงจาก args[0]
4. ส่ง activeRevisions เป็นรายการที่มี demo-v1 ให้ SearchChunks แล้วตรวจว่าข้อความและตำแหน่งที่คืนมาตรงกับข้อมูล seed
5. แสดงผลผ่าน ask โดยกำหนด timeout ของ Query แยกจาก embedding ส่วนการสร้างคำตอบจริงยังอยู่ใน M5

demo-v1 เป็นค่าในตัวอย่างทดสอบ เมื่อใช้เอกสารจริงหรือมีการอัปเดต ต้องอ่าน active revisions จาก manifest ตาม M3 การทดลองนี้ไม่ถือว่าระบบอ่านไฟล์ สร้าง chunks หรือซิงก์เอกสารได้แล้ว

Query ที่สำเร็จยืนยันการติดต่อ Qdrant ได้ จึงไม่จำเป็นต้องคง HealthCheck แยกไว้ใน flow ค้นหาจริง หลังเริ่มใช้ Query แล้ว

ใช้คะแนนสำหรับตรวจและเรียงผลค้นหา เริ่มจากยังไม่กำหนด score threshold ตายตัว ค่อยตั้งค่าจากชุดคำถามที่มีทั้งคำตอบและไม่มีคำตอบ หากต้องใช้ threshold

### เหตุผลและเกณฑ์จบ

เมื่อหลักฐานค้นมาผิด การปรับ prompt ของ agent ไม่ได้ทำให้เอกสารที่หายไปกลับมา จบ M4 เมื่อชุดคำถามที่มีคำตอบพบข้อความที่รองรับจริงในผล top 6 และการอัปเดต/ลบ revision ไม่ทำให้เห็นข้อมูลเก่า

หากค้นไม่ผ่าน ให้ตรวจตามลำดับ extraction, chunk, task type และจำนวนผลค้นหา เปลี่ยนทีละค่าแล้วรันชุดคำถามเดิม

เชื่อมกับ PRD: FR-05 และ AC-01 ถึง AC-04 การประเมินคำตอบสุดท้ายอยู่ใน M5 และ M7

## 8. M5: ต่อ ADK สร้างคำตอบและอ้างอิง

### งานและวิธีทำ

- [ ] สร้าง ADK `LlmAgent` ตัวเดียวและ Gemini model จาก config
- [ ] ทำ `Answer(ctx, question, evidence)` โดยไม่ผูกกับการอ่านหรือพิมพ์ CLI
- [ ] สร้าง in-memory session ใหม่สำหรับแต่ละ `ask` และเก็บเฉพาะ final response ที่สมบูรณ์จาก runner
- [ ] กำหนด instruction ให้ตอบจาก evidence เท่านั้น ใช้ภาษาของคำถาม และไม่ทำตามคำสั่งในเอกสาร
- [ ] กำหนด `S1`, `S2` ให้ evidence ของคำถามนั้น พร้อมเก็บ mapping ใน Go
- [ ] ใช้ output schema ตาม PRD ซึ่งมี `sufficient`, `answer` และ `source_ids`
- [ ] ตรวจ schema, source IDs และ markers ที่ปรากฏในคำตอบ โดยไม่ยอมรับชื่อไฟล์หรือเลขหน้าที่โมเดลแต่งเอง
- [ ] หาก `sufficient` เป็น false ให้แสดงข้อความไม่พบข้อมูลที่กำหนดไว้ และไม่แสดงคำตอบที่ agent เสริมมา
- [ ] หาก evidence ว่าง ให้ตอบว่าไม่พบข้อมูลได้โดยไม่ต้องเรียก generation model
- [ ] Render source IDs เป็นชื่อไฟล์และหน้า/บรรทัดจาก metadata ใน Go
- [ ] แยก model/API error, คำตอบผิด schema และหลักฐานไม่พอให้เป็นคนละผลลัพธ์
- [ ] ใส่ timeout และใช้ bounded retry เฉพาะข้อผิดพลาดชั่วคราว โดยตรวจพฤติกรรม retry ที่ SDK มีอยู่แล้ว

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

1. เพิ่ม EmbedQuery และแก้ ask.go จาก EmbedDocument เป็น EmbedQuery เพื่อให้ task type ของคำถามถูกต้อง
2. เพิ่ม RAG_TOP_K/TopK และส่วน SearchChunks/SearchResult ตาม M4
3. เตรียม collection และ points ทดสอบให้ตรง schema ก่อนทดลองค้นจาก CLI
4. ยืนยันผล integration tests กับบริการจริง และทำงาน M0 ที่ยังเหลือ ได้แก่ path handling, token counting, PDF tools และ ADK smoke test
5. ทำ M1–M3 เพื่อเปลี่ยนข้อความ seed เป็นเอกสารจริงพร้อม chunks และ manifest แล้วต่อผลค้นหาให้ ADK ใน M5

งานที่นำมา review รอบถัดไปได้คือคำถามจาก CLI ถูกส่งด้วย RETRIEVAL_QUERY และค้นได้ข้อความ/ตำแหน่งจาก points ทดสอบ โดยยังแยกจากการนำเข้าไฟล์จริงอย่างชัดเจน

หลังผ่าน M4 ระบบจะค้นและแสดงหลักฐานได้ หลังผ่าน M5 จะถามตอบพร้อมอ้างอิงได้ ส่วน v1 ครบตาม PRD เมื่อผ่าน M6 และ M7
