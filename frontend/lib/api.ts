import { z } from "zod";

const knowledgeBaseSchema = z.object({ id: z.string(), name: z.string() });

const documentSchema = z.object({
  id: z.string(),
  original_name: z.string(),
  status: z.enum(["processing", "ready", "failed"]),
});

const replySchema = z.object({
  knowledge_base_id: z.string(),
  answers: z.array(
    z.object({
      text: z.string(),
      sources: z
        .array(
          z.object({
            chunk_id: z.string(),
            document_id: z.string(),
            file_name: z.string(),
            heading_path: z.string(),
          }),
        )
        .min(1),
    }),
  ),
  missing: z.array(z.string()),
});
export type Reply = z.infer<typeof replySchema>;

export class ApiError extends Error {
  constructor(readonly status: number) {
    super(`HTTP ${status}`);
  }
}

async function request<T>(url: string, schema: z.ZodType<T>, init?: RequestInit): Promise<T> {
  const response = await fetch(url, init);
  if (!response.ok) throw new ApiError(response.status);
  const parsed = schema.safeParse(await response.json());
  if (!parsed.success) throw new Error("Unexpected API response format.");
  return parsed.data;
}

function jsonPost(body: Record<string, string>): RequestInit {
  return {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  };
}

export const knowledgeBasesUrl = "/api/knowledge-bases";
export const documentsUrl = (id: string) => `${knowledgeBasesUrl}/${id}/documents`;

export function getKnowledgeBases() {
  return request(knowledgeBasesUrl, z.array(knowledgeBaseSchema));
}

export function createKnowledgeBase(name: string) {
  return request(knowledgeBasesUrl, knowledgeBaseSchema, jsonPost({ name }));
}

export function getDocuments(url: string) {
  return request(url, z.array(documentSchema));
}

export async function uploadDocument(knowledgeBaseId: string, file: File) {
  const body = new FormData();
  body.append("file", file);
  const response = await fetch(documentsUrl(knowledgeBaseId), { method: "POST", body });
  if (!response.ok) {
    if (response.status === 400) throw new Error("Check that the file contains text and uses UTF-8 encoding.");
    throw new Error(`Upload failed (HTTP ${response.status})`);
  }
}

export async function askQuestion(knowledgeBaseId: string, question: string) {
  const reply = await request(
    `${knowledgeBasesUrl}/${knowledgeBaseId}/questions`,
    replySchema,
    jsonPost({ question }),
  );
  if (reply.knowledge_base_id !== knowledgeBaseId) {
    throw new Error("The answer belongs to a different knowledge base.");
  }
  return reply;
}
