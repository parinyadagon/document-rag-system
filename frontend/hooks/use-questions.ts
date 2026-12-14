import { useRef, useState } from "react";
import { generateId, type ThreadMessageLike } from "@assistant-ui/react";
import { ApiError, askQuestion } from "@/lib/api";

type Chat = { messages: ThreadMessageLike[]; running: boolean };
const emptyChat: Chat = { messages: [], running: false };

export function useQuestions(knowledgeBaseId: string | undefined, ready: number, refreshFiles: () => void) {
  const [chats, setChats] = useState<Record<string, Chat>>({});
  const inFlight = useRef(new Set<string>());
  const chat = knowledgeBaseId ? (chats[knowledgeBaseId] ?? emptyChat) : emptyChat;

  function append(id: string, message: ThreadMessageLike) {
    setChats((previous) => ({
      ...previous,
      [id]: {
        messages: [...(previous[id]?.messages ?? []), message],
        running: message.role === "user",
      },
    }));
  }

  async function send(question: string) {
    if (!knowledgeBaseId || !ready || !question || inFlight.current.has(knowledgeBaseId)) return;
    inFlight.current.add(knowledgeBaseId);
    append(knowledgeBaseId, { id: generateId(), role: "user", content: question });
    const id = generateId();
    try {
      const reply = await askQuestion(knowledgeBaseId, question);
      append(knowledgeBaseId, {
        id,
        role: "assistant",
        content: [...reply.answers.map((answer) => answer.text), ...reply.missing].join("\n\n"),
        metadata: { custom: { reply } },
      });
    } catch (cause) {
      const unavailable = cause instanceof ApiError && cause.status === 409;
      if (unavailable) refreshFiles();
      append(knowledgeBaseId, {
        id,
        role: "assistant",
        content: unavailable
          ? "No files are ready to search in this knowledge base yet."
          : "Couldn’t load the answer. Please ask again.",
      });
    } finally {
      inFlight.current.delete(knowledgeBaseId);
    }
  }

  function reset() {
    if (!knowledgeBaseId || inFlight.current.has(knowledgeBaseId)) return;
    setChats((previous) => ({ ...previous, [knowledgeBaseId]: emptyChat }));
  }

  return { ...chat, send, reset };
}
