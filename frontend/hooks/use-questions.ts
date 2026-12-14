import { useRef, useState } from "react";
import { generateId, type ThreadMessageLike } from "@assistant-ui/react";
import { ApiError, askQuestion } from "@/lib/api";

type Chat = { messages: ThreadMessageLike[]; running: boolean };
const emptyChat: Chat = { messages: [], running: false };

export function useQuestions(topicId: string | undefined, ready: number, refreshFiles: () => void) {
  const [chats, setChats] = useState<Record<string, Chat>>({});
  const inFlight = useRef(new Set<string>());
  const chat = topicId ? (chats[topicId] ?? emptyChat) : emptyChat;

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
    if (!topicId || !ready || !question || inFlight.current.has(topicId)) return;
    inFlight.current.add(topicId);
    append(topicId, { id: generateId(), role: "user", content: question });
    const id = generateId();
    try {
      const reply = await askQuestion(topicId, question);
      append(topicId, {
        id,
        role: "assistant",
        content: [...reply.answers.map((answer) => answer.text), ...reply.missing].join("\n\n"),
        metadata: { custom: { reply } },
      });
    } catch (cause) {
      const unavailable = cause instanceof ApiError && cause.status === 409;
      if (unavailable) refreshFiles();
      append(topicId, {
        id,
        role: "assistant",
        content: unavailable ? "No files are ready to search in this topic yet." : "Couldn’t load the answer. Please ask again.",
      });
    } finally {
      inFlight.current.delete(topicId);
    }
  }

  function reset() {
    if (!topicId || inFlight.current.has(topicId)) return;
    setChats((previous) => ({ ...previous, [topicId]: emptyChat }));
  }

  return { ...chat, send, reset };
}
