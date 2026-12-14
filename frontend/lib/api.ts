import { z } from "zod";

const topicSchema = z.object({ id: z.string(), name: z.string() });

const documentSchema = z.object({
  id: z.string(),
  original_name: z.string(),
  status: z.enum(["processing", "ready", "failed"]),
});

const replySchema = z.object({
  topic_id: z.string(),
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

export const topicsUrl = "/api/topics";
export const documentsUrl = (id: string) => `${topicsUrl}/${id}/documents`;

export function getTopics() {
  return request(topicsUrl, z.array(topicSchema));
}

export function createTopic(name: string) {
  return request(topicsUrl, topicSchema, jsonPost({ name }));
}

export function getDocuments(url: string) {
  return request(url, z.array(documentSchema));
}

export async function uploadDocument(topicId: string, file: File) {
  const body = new FormData();
  body.append("file", file);
  const response = await fetch(documentsUrl(topicId), { method: "POST", body });
  if (!response.ok) {
    if (response.status === 400) throw new Error("Check that the file contains text and uses UTF-8 encoding.");
    throw new Error(`Upload failed (HTTP ${response.status})`);
  }
}

export async function askQuestion(topicId: string, question: string) {
  const reply = await request(`${topicsUrl}/${topicId}/questions`, replySchema, jsonPost({ question }));
  if (reply.topic_id !== topicId) throw new Error("The answer belongs to a different topic.");
  return reply;
}
