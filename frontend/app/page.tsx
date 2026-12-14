"use client";

import { useRef, useState } from "react";
import { Files, Folder, Menu, SquarePen } from "lucide-react";
import { ChatPanel } from "@/components/chat/chat-panel";
import { DocumentPanel } from "@/components/documents/document-panel";
import { CreateTopicDialog } from "@/components/topics/create-topic-dialog";
import { TopicSidebar } from "@/components/topics/topic-sidebar";
import { Button } from "@/components/ui/button";
import { Sheet, SheetContent, SheetTitle } from "@/components/ui/sheet";
import { useTopics } from "@/hooks/use-topics";
import { useDocuments } from "@/hooks/use-documents";
import { useQuestions } from "@/hooks/use-questions";
import { APP_NAME } from "@/lib/app-name";

export default function Home() {
  const topics = useTopics();
  const topicId = topics.active?.id;
  const files = useDocuments(topicId);
  const chat = useQuestions(topicId, files.ready, files.reload);
  const [panel, setPanel] = useState<"topics" | "files" | null>(null);
  const [creating, setCreating] = useState(false);
  const picker = useRef<HTMLInputElement>(null);

  function openCreate() {
    setPanel(null);
    setCreating(true);
  }

  function chooseFiles() {
    picker.current?.click();
  }

  const sidebar = (
    <TopicSidebar
      state={topics}
      onCreate={openCreate}
      onSelect={(id) => {
        topics.select(id);
        setPanel(null);
      }}
    />
  );
  const documents = <DocumentPanel files={files} hasTopic={!!topicId} onUpload={chooseFiles} />;

  return (
    <div className="workspace">
      <div className="rail">{sidebar}</div>
      <main className="flex min-h-0 min-w-0 flex-col">
        <header className="toolbar">
          <Button
            className="mobile"
            variant="ghost"
            size="icon-lg"
            aria-label="รายการเรื่อง"
            onClick={() => setPanel("topics")}
          >
            <Menu />
          </Button>
          <Folder />
          <h1 className="truncate">{topics.active?.name ?? APP_NAME}</h1>
          <Button
            variant="outline"
            size="icon-lg"
            className="new-chat ml-auto"
            title="เริ่มบทสนทนาใหม่"
            aria-label="เริ่มบทสนทนาใหม่"
            disabled={!chat.messages.length || chat.running}
            onClick={chat.reset}
          >
            <SquarePen />
          </Button>
          <Button
            className="mobile"
            variant="ghost"
            size="icon-lg"
            aria-label="เอกสาร"
            onClick={() => setPanel("files")}
          >
            <Files />
          </Button>
        </header>
        <ChatPanel
          key={topicId}
          chat={chat}
          ready={files.ready}
          hasTopic={!!topicId}
          processing={files.processing}
          loading={topics.isLoading || files.isLoading}
          error={!!(files.error || (!topicId && topics.error))}
          onRetry={topicId ? files.reload : topics.reload}
          onStart={topicId ? chooseFiles : openCreate}
        />
      </main>
      <div className="rail">{documents}</div>

      <Sheet
        open={!!panel}
        onOpenChange={(open) => {
          if (!open) setPanel(null);
        }}
      >
        {panel && (
          <SheetContent side={panel === "topics" ? "left" : "right"} aria-describedby={undefined}>
            <SheetTitle className="sr-only">{panel === "topics" ? "รายการเรื่อง" : "เอกสาร"}</SheetTitle>
            {panel === "topics" ? sidebar : documents}
          </SheetContent>
        )}
      </Sheet>
      <CreateTopicDialog open={creating} onClose={() => setCreating(false)} create={topics.create} />
      <input
        type="file"
        hidden
        ref={picker}
        accept=".md"
        multiple
        onChange={(event) => {
          const selection = Array.from(event.target.files ?? []);
          event.target.value = "";
          if (!selection.length) return;
          if (window.matchMedia("(max-width: 970px)").matches) setPanel("files");
          void files.upload(selection);
        }}
      />
    </div>
  );
}
