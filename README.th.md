# Document RAG System

[English](README.md) · **ภาษาไทย**

**Document RAG System** เป็นเว็บแอปพลิเคชันสำหรับถามตอบจากเอกสาร Markdown ด้วยเทคนิค Retrieval-Augmented Generation (RAG) ระบบจะค้นหาข้อความที่เกี่ยวข้องกับคำถามจากเอกสารในฐานความรู้ที่ผู้ใช้เลือก แล้วให้ Gemini สร้างคำตอบจากข้อมูลที่ค้นพบ

คำตอบแต่ละประเด็นจะมีแหล่งอ้างอิงระบุชื่อไฟล์และหัวข้อในเอกสาร หากข้อมูลที่ค้นพบไม่เพียงพอ ระบบจะแยกแสดงประเด็นที่ยังตอบไม่ได้

[สถาปัตยกรรม](#architecture) · [วิธีรัน](#quick-start) · [ลองใช้งาน](#demo) · [HTTP API](#http-api) · [การทดสอบ](#testing)

![หน้าจอเริ่มต้นเมื่อเลือกฐานความรู้ python 101 มีไฟล์ python-guide.md พร้อมค้นและช่องถามที่ยังว่าง](docs/images/document-qa.png)

<a name="architecture"></a>

## สถาปัตยกรรม

![Next.js ส่งคำขอไปยัง Go API ซึ่งใช้ PostgreSQL เก็บข้อมูลเอกสาร บันทึกไฟล์ต้นฉบับในเครื่อง ค้นข้อความใน Qdrant และเรียก Gemini API](docs/images/architecture.png)

| องค์ประกอบ | หน้าที่ |
| --- | --- |
| Next.js | ให้ผู้ใช้จัดการฐานความรู้ อัปโหลดเอกสาร และถามคำถาม |
| Go API (Echo) | จัดทำดัชนี ค้นข้อความในฐานความรู้ที่เลือก และตรวจแหล่งอ้างอิง |
| Gemini API | สร้างเวกเตอร์สำหรับเอกสารและคำถาม แล้วสร้างคำตอบจากข้อความที่ค้นพบ |
| Local File Storage | เก็บไฟล์ Markdown ต้นฉบับไว้ใน `data/uploads/` |
| PostgreSQL | เก็บข้อมูลฐานความรู้ ชื่อไฟล์ และสถานะเอกสาร |
| Qdrant | เก็บข้อความและเวกเตอร์เพื่อค้นหาตามความหมาย |

[ดูขั้นตอนการทำดัชนีและการตอบคำถาม](ARCHITECTURE.md)

<a name="quick-start"></a>

## วิธีรันในเครื่อง

**ขอบเขตของ MVP** แอปรันในเครื่องแบบ workspace เดียวโดยไม่ต้องล็อกอิน การทำดัชนีอยู่ในคำขออัปโหลดแต่ละไฟล์ เว็บเก็บประวัติแชตแยกตามฐานความรู้จนกว่าจะรีเฟรช และส่งเฉพาะคำถามล่าสุดให้ Go

เตรียม Docker พร้อม Docker Compose, Go 1.27.1, Node.js 24 พร้อม npm และ Gemini API key คำสั่งด้านล่างใช้ Bash บน Linux ให้เปิดเทอร์มินัลสองหน้าต่างที่โฟลเดอร์หลักของโปรเจกต์

**การอัปเกรดระบบเดิม**

ฐานข้อมูลใหม่จะสร้าง `knowledge_bases` และ `documents.knowledge_base_id` โดยตรง หากฐานข้อมูลเดิมยังใช้ `topics` และ `documents.topic_id` ให้สำรองข้อมูลและปรับโครงสร้างแยกก่อนเริ่ม API เพราะ Goose จะไม่รัน migration ที่เคยใช้แล้วซ้ำ คงรหัสเอกสารเดิมไว้เพื่อให้ใช้ไฟล์และเวกเตอร์เดิมได้

โปรแกรมที่เรียก API ต้องเปลี่ยนจาก `/api/topics` เป็น `/api/knowledge-bases` และจาก `topic_id` เป็น `knowledge_base_id` เส้นทางเดิมจะตอบ 404

**1. เปิดฐานข้อมูลและเตรียมไฟล์ตั้งค่า** ในเทอร์มินัลแรก

```bash
docker compose up -d
docker compose ps
cd backend
cp -n .env.example .env
```

กรอกสองค่านี้ใน `backend/.env` โดยเลือกโมเดลตอบคำถามที่บัญชีเรียกได้ ค่าเริ่มต้นของ `DB_*` ตรงกับ Docker Compose แล้ว

```dotenv
GEMINI_API_KEY=your_gemini_api_key
GEMINI_MODEL=gemini-3.6-flash
```

ไฟล์ต้นฉบับอยู่ใน `data/uploads/` ฝั่ง Go ส่งข้อความและคำถามไปยัง Gemini API เพื่อสร้าง embedding และส่งคำถามพร้อมหลักฐานที่ค้นได้เพื่อสร้างคำตอบ

**2. เปิด Go API** จากหน้าต่างเดิมใน `backend/` เมื่อเริ่มทำงาน Go รัน Goose migrations แล้วสร้างหรือตรวจสอบ collection `document_chunks` ใน Qdrant

```bash
go run ./cmd/api
```

**3. เปิดเว็บ** ในเทอร์มินัลที่สองจากโฟลเดอร์หลักของโปรเจกต์

```bash
cd frontend
npm ci
npm run dev
```

เปิด [Document RAG System](http://localhost:3000) หรือ [ตรวจการเชื่อมต่อผ่าน Next.js](http://localhost:3000/api/health) ซึ่งจะคืน HTTP 200 พร้อม `[]` เมื่อเข้าถึง Go API ได้

<details>
<summary>พอร์ตที่ใช้และวิธีเปิดระบบเดิมอีกครั้ง</summary>

| บริการ | พอร์ตในเครื่อง |
| --- | --- |
| Next.js | `3000` |
| Go API | `8080` |
| PostgreSQL | `5433` |
| Qdrant | `6333` สำหรับ HTTP และ `6334` สำหรับ gRPC |

กด `Ctrl+C` ในหน้าต่าง Go และ Next.js จากรากโปรเจกต์ใช้ `docker compose stop` เพื่อหยุดฐานข้อมูล และ `docker compose start` เพื่อเปิดคอนเทนเนอร์เดิม จากนั้นรัน Go และ Next.js อีกครั้ง

> ใน `compose.yml` ปัจจุบัน volume `rag_postgres` ผูกกับ `/var/lib/postgressql/data` แต่ PostgreSQL เขียนที่ `/var/lib/postgresql/data` ควรสำรองฐานข้อมูลก่อนลบหรือสร้างคอนเทนเนอร์ใหม่ เพราะคอนเทนเนอร์ใหม่อาจไม่เห็นข้อมูลเดิม

</details>

<a name="demo"></a>

## ลองถามจากสองไฟล์

สร้างฐานความรู้ **คู่มือทีม A** แล้วอัปโหลดไฟล์ต่อไปนี้พร้อมกัน เว็บส่งทีละไฟล์ รองรับ `.md` ที่มีเนื้อหาเป็น UTF-8 ขนาดไม่เกิน 1 MiB ต่อไฟล์

**`setup.md`**

```markdown
# การติดตั้ง
ทีม A ใช้ Go 1.27.1 สำหรับพัฒนา API
```

**`testing.md`**

```markdown
# การทดสอบ
เปิด Docker แล้วรัน `go test ./...` จากโฟลเดอร์ backend
```

เมื่อทั้งสองไฟล์แสดงสถานะ **Ready** ให้ถามว่า

> ทีมใช้ Go เวอร์ชันไหน รันเทสต์อย่างไร และใครอนุมัติการปล่อยระบบ?

| ประเด็น | ผลที่คาดหวัง | หลักฐาน |
| --- | --- | --- |
| เวอร์ชัน Go | Go 1.27.1 | `setup.md` → การติดตั้ง |
| วิธีรันเทสต์ | เปิด Docker แล้วรัน `go test ./...` จาก `backend/` | `testing.md` → การทดสอบ |
| ผู้อนุมัติ | แจ้งว่าหาข้อมูลไม่พบ | อยู่ใน `missing` |

**ทดสอบการแยกฐานความรู้** สร้าง **คู่มือทีม B** แล้วอัปโหลด `setup.md` ที่ระบุ Go คนละเวอร์ชัน สลับกลับมาถามในทีม A คำตอบควรอ้างอิงเฉพาะไฟล์ของทีม A

## HTTP API

<details>
<summary>ดู API ทั้ง 6 รายการและรูปแบบข้อมูลที่ใช้</summary>

เรียกผ่าน Next.js ที่ `http://localhost:3000` หรือเรียก Go โดยตรงที่ `http://127.0.0.1:8080` แทน `:knowledge_base_id` ด้วย UUID ที่ได้จากการสร้างหรือดึงรายการฐานความรู้

| Method | Path | ข้อมูลที่ส่งหรือผลลัพธ์ |
| --- | --- | --- |
| GET | `/api/health` | ตรวจว่า API ตอบสนอง |
| GET | `/api/knowledge-bases` | รายการฐานความรู้ เรียงจากใหม่ไปเก่า |
| POST | `/api/knowledge-bases` | ส่ง `{"name":"คู่มือทีม A"}` ได้ HTTP 201 พร้อมข้อมูลฐานความรู้ |
| GET | `/api/knowledge-bases/:knowledge_base_id/documents` | ไฟล์ทุกสถานะ ได้แก่ `processing`, `ready` และ `failed` |
| POST | `/api/knowledge-bases/:knowledge_base_id/documents` | ส่ง `multipart/form-data` ฟิลด์ `file` ครั้งละหนึ่งไฟล์ ได้สถานะและจำนวนส่วนที่จัดทำดัชนี |
| POST | `/api/knowledge-bases/:knowledge_base_id/questions` | ส่ง `{"question":"ทีมใช้ Go เวอร์ชันไหน?"}` ได้ `knowledge_base_id`, `answers` และ `missing` |

แต่ละรายการใน `answers` มี `text` และ `sources` ที่ระบุ `chunk_id`, `document_id`, `file_name` และ `heading_path` หากฐานความรู้นั้นยังไม่มีไฟล์พร้อมค้น API จะตอบ HTTP 409 พร้อม `knowledge_base_has_no_ready_documents`

</details>

<a name="testing"></a>

## การทดสอบ

เปิด Docker ก่อนทดสอบ Backend และเริ่มรันคำสั่งแต่ละชุดจากโฟลเดอร์หลักของโปรเจกต์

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

## แผนพัฒนาต่อ

- [ ] ประเมินความแม่นยำของการค้นหาและการอ้างอิง (RAG Evaluation)
- [ ] จัดทำดัชนีเอกสารเบื้องหลัง (Background Worker)
- [ ] รองรับไฟล์ PDF ที่เลือกข้อความได้
- [ ] เพิ่ม CLI สำหรับอัปโหลดเอกสารและถามคำถาม
