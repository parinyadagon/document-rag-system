import { MessagePrimitive, useAuiState } from "@assistant-ui/react";
import { ChevronRight, FileText, Layers, LoaderCircle } from "lucide-react";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import type { Reply } from "@/lib/api";
import { APP_NAME } from "@/lib/app-name";

export function Answer() {
  const message = useAuiState((state) => state.message);
  const reply = message.metadata.custom.reply as Reply | undefined;

  if (message.status?.type === "running") {
    return (
      <MessagePrimitive.Root
        className="answer flex items-center gap-2 text-muted-foreground"
        role="status"
      >
        <LoaderCircle className="size-4 animate-spin" />
        กำลังค้นคำตอบจากเอกสาร…
      </MessagePrimitive.Root>
    );
  }

  return (
    <MessagePrimitive.Root className="answer">
      <div className="mb-2 flex items-center gap-1.5 font-semibold text-primary">
        <Layers className="size-4" />
        {APP_NAME}
      </div>
      {!reply && (
        <Alert variant="destructive">
          <AlertDescription>
            <MessagePrimitive.Parts />
          </AlertDescription>
        </Alert>
      )}
      {reply?.answers.map((part, index) => (
        <div key={index} className="mb-3">
          <p className="whitespace-pre-wrap">{part.text}</p>
          <ul className="mt-1.5 flex flex-wrap gap-1.5" aria-label="แหล่งอ้างอิง">
            {part.sources.map((source, i) => (
              <li className="source" key={`${source.chunk_id}-${i}`}>
                <FileText />
                <span>{source.file_name}</span>
                <ChevronRight />
                <strong>{source.heading_path || "ไม่มีหัวข้อ"}</strong>
              </li>
            ))}
          </ul>
        </div>
      ))}
      {reply && reply.missing.length > 0 && (
        <Alert>
          <AlertTitle>ข้อมูลที่ยังไม่พบในเอกสาร</AlertTitle>
          <AlertDescription>
            {reply.missing.map((item, index) => (
              <p key={index}>{item}</p>
            ))}
          </AlertDescription>
        </Alert>
      )}
    </MessagePrimitive.Root>
  );
}
