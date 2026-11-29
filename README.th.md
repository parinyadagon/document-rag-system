# Document RAG System

[English](README.md) · **ภาษาไทย**

Document RAG System คือโปรเจกต์ค้นหาและถามตอบจากเอกสารส่วนตัวด้วย Go, Qdrant, Gemini และ Google Agent Development Kit (ADK) รุ่นแรกตั้งเป้าให้ถามตอบจากไฟล์ PDF, Markdown และ TXT ทั้งภาษาไทยและอังกฤษ พร้อมอ้างอิงหน้าเอกสารหรือช่วงบรรทัดต้นทาง

## ฟีเจอร์และสถานะการพัฒนา

| สถานะ | ฟีเจอร์ |
|---|---|
| มีแล้ว | โครงคำสั่ง `ingest` และ `ask` ด้วย Cobra, โหลด config จาก `.env`, ตรวจการเชื่อมต่อ Qdrant และสร้าง document embedding จากข้อความทดสอบด้วย Gemini |
| กำลังพัฒนา (M0) | เพิ่ม query embedding และทดสอบการทำงานเบื้องต้นของ Qdrant, Gemini, เครื่องมืออ่าน PDF และ ADK |
| วางแผนไว้สำหรับ v1 | นำเข้าและซิงก์ไฟล์ PDF, Markdown และ TXT ค้นเอกสารไทยและอังกฤษด้วย Qdrant แล้วตอบคำถามพร้อมอ้างอิงต้นทางด้วย ADK |

คำสั่งที่วางไว้สำหรับ v1 คือ `rag ingest ./docs` สำหรับนำเข้าเอกสาร และ `rag ask "ค่า timeout เริ่มต้นเท่าไร?"` สำหรับถามคำถาม

## เริ่มต้นใช้งาน

เปิด Git Bash ในโฟลเดอร์หลักของโปรเจกต์และใช้ Go 1.27.1 ขึ้นไป ดู help ของ CLI ได้ก่อนตั้งค่าบริการ

```bash
go run ./cmd/rag --help
```

หากต้องการลองเชื่อมต่อบริการ ให้ติดตั้ง Docker พร้อม Compose และเตรียม Gemini API key

1. ถ้ายังไม่มีไฟล์ `.env` ให้คัดลอกไฟล์ตัวอย่าง แล้วตั้งค่า `GEMINI_API_KEY` ใน `.env`

   ```bash
   cp .env.example .env
   ```

2. เปิด Qdrant

   ```bash
   docker compose -f compose.yml up -d
   ```

3. รัน [smoke tests ของ CLI และ integration tests](IMPLEMENTATION_PLAN.md#smoke-tests) เพื่อตรวจการเชื่อมต่อ Qdrant และ Gemini

## เอกสารโปรเจกต์

- [PRD](PRD.md) ระบุขอบเขต v1 ข้อกำหนด และเกณฑ์ตรวจรับ
- [แผน implement](IMPLEMENTATION_PLAN.md) รวมแผนพัฒนา การตั้งค่า และวิธีทดสอบ
