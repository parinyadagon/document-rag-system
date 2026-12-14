import Image from "next/image";
import {
  AssistantRuntimeProvider,
  ComposerPrimitive,
  MessagePrimitive,
  ThreadPrimitive,
  useExternalStoreRuntime,
  type ThreadMessageLike,
} from "@assistant-ui/react";
import {
  ArrowUp,
  ArrowUpRight,
  CloudUpload,
  CodeXml,
  FileText,
  Layers,
  Lightbulb,
  Plus,
} from "lucide-react";
import { Answer } from "@/components/chat/answer";
import { Button } from "@/components/ui/button";
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";
import { Skeleton } from "@/components/ui/skeleton";
import type { useQuestions } from "@/hooks/use-questions";

const suggestions = [
  { label: "สรุปเนื้อหาสำคัญ", icon: FileText },
  { label: "อธิบายแนวคิดหลัก", icon: Lightbulb },
  { label: "มีตัวอย่างอะไรบ้าง", icon: CodeXml },
];

type Props = {
  chat: ReturnType<typeof useQuestions>;
  ready: number;
  loading: boolean;
  hasTopic: boolean;
  processing: boolean;
  error: boolean;
  onRetry: () => void;
  onStart: () => void;
};

function Welcome({ ready, loading, hasTopic, processing, error, onRetry, onStart }: Props) {
  if (loading) return <Skeleton className="m-auto h-40 w-2/3" />;

  let title = "อยากรู้อะไรจากเอกสาร?";
  let description = `ค้นหาคำตอบจาก ${ready} ไฟล์ในเรื่องนี้`;
  if (!ready) {
    title = hasTopic ? "เพิ่มเอกสารเพื่อเริ่มถาม" : "สร้างเรื่องแรกของคุณ";
    description = hasTopic ? "เลือกไฟล์ Markdown (.md) จากเครื่องของคุณ" : "ตั้งชื่อเรื่อง แล้วเพิ่มเอกสารที่ต้องการค้น";
    if (processing) {
      title = "กำลังเตรียมเอกสาร";
      description = "เริ่มถามได้ทันทีที่มีไฟล์พร้อมค้น";
    }
    if (error) {
      title = "โหลดข้อมูลไม่สำเร็จ";
      description = "ตรวจสอบการเชื่อมต่อกับเซิร์ฟเวอร์แล้วลองอีกครั้ง";
    }
  }

  return (
    <Empty className="welcome">
      <EmptyHeader>
        <Image src="/book.png" alt="" width={390} height={260} priority unoptimized />
        <EmptyTitle>
          <h2>{title}</h2>
        </EmptyTitle>
        <EmptyDescription>{description}</EmptyDescription>
      </EmptyHeader>
      {ready > 0 ? (
        <div className="prompts">
          {suggestions.map(({ label, icon: Icon }) => (
            <ThreadPrimitive.Suggestion key={label} prompt={label} send asChild>
              <Button variant="outline" className="suggest">
                <Icon data-icon="inline-start" />
                {label}
                <ArrowUpRight data-icon="inline-end" />
              </Button>
            </ThreadPrimitive.Suggestion>
          ))}
        </div>
      ) : error ? (
        <Button onClick={onRetry}>ลองอีกครั้ง</Button>
      ) : (
        !processing && (
          <Button size="lg" onClick={onStart}>
            {hasTopic ? <CloudUpload data-icon="inline-start" /> : <Plus data-icon="inline-start" />}
            {hasTopic ? "อัปโหลดไฟล์" : "สร้างเรื่อง"}
          </Button>
        )
      )}
    </Empty>
  );
}

export function ChatPanel(props: Props) {
  const { chat, ready } = props;
  const runtime = useExternalStoreRuntime<ThreadMessageLike>({
    messages: chat.messages,
    convertMessage: (message) => message,
    isRunning: chat.running,
    isDisabled: !ready,
    isSendDisabled: chat.running,
    onNew: async (message) => {
      const text = message.content.find((part) => part.type === "text");
      if (text) await chat.send(text.text.trim());
    },
  });

  return (
    <AssistantRuntimeProvider runtime={runtime}>
      <ThreadPrimitive.Root className="flex min-h-0 flex-1 flex-col">
        <ThreadPrimitive.Viewport className="conversation">
          <ThreadPrimitive.Empty>
            <Welcome {...props} />
          </ThreadPrimitive.Empty>
          <ThreadPrimitive.Messages>
            {({ message }) =>
              message.role === "user" ? (
                <MessagePrimitive.Root className="question">
                  <MessagePrimitive.Parts />
                </MessagePrimitive.Root>
              ) : (
                <Answer />
              )
            }
          </ThreadPrimitive.Messages>
        </ThreadPrimitive.Viewport>
        <div className="composer-wrap">
          <ComposerPrimitive.Root className="composer">
            <ComposerPrimitive.Input
              aria-label="คำถาม"
              minRows={1}
              maxRows={6}
              disabled={!ready}
              placeholder={ready ? "ถามเกี่ยวกับเรื่องนี้…" : "รอไฟล์พร้อมค้น…"}
            />
            <div className="flex items-center justify-between gap-3">
              <span className="scope">
                <Layers />
                {ready} ไฟล์พร้อมค้น
              </span>
              <ComposerPrimitive.Send asChild>
                <Button className="send" size="icon-lg" aria-label="ส่งคำถาม">
                  <ArrowUp />
                </Button>
              </ComposerPrimitive.Send>
            </div>
          </ComposerPrimitive.Root>
        </div>
      </ThreadPrimitive.Root>
    </AssistantRuntimeProvider>
  );
}
