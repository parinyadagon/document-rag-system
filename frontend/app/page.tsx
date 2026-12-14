"use client";

import { useRef, useState } from "react";
import { Files, Folder, Menu, SquarePen } from "lucide-react";
import { ChatPanel } from "@/components/chat/chat-panel";
import { DocumentPanel } from "@/components/documents/document-panel";
import { CreateKnowledgeBaseDialog } from "@/components/knowledge-bases/create-knowledge-base-dialog";
import { KnowledgeBaseSidebar } from "@/components/knowledge-bases/knowledge-base-sidebar";
import { Button } from "@/components/ui/button";
import { Sheet, SheetContent, SheetTitle } from "@/components/ui/sheet";
import { useKnowledgeBases } from "@/hooks/use-knowledge-bases";
import { useDocuments } from "@/hooks/use-documents";
import { useQuestions } from "@/hooks/use-questions";
import { APP_NAME } from "@/lib/app-name";

export default function Home() {
  const knowledgeBases = useKnowledgeBases();
  const knowledgeBaseId = knowledgeBases.active?.id;
  const files = useDocuments(knowledgeBaseId);
  const chat = useQuestions(knowledgeBaseId, files.ready, files.reload);
  const [panel, setPanel] = useState<"knowledge-bases" | "files" | null>(null);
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
    <KnowledgeBaseSidebar
      state={knowledgeBases}
      onCreate={openCreate}
      onSelect={(id) => {
        knowledgeBases.select(id);
        setPanel(null);
      }}
    />
  );
  const documents = (
    <DocumentPanel files={files} hasKnowledgeBase={!!knowledgeBaseId} onUpload={chooseFiles} />
  );

  return (
    <div className="workspace">
      <div className="rail">{sidebar}</div>
      <main className="flex min-h-0 min-w-0 flex-col">
        <header className="toolbar">
          <Button
            className="mobile"
            variant="ghost"
            size="icon-lg"
            aria-label="Knowledge Bases"
            onClick={() => setPanel("knowledge-bases")}
          >
            <Menu />
          </Button>
          <Folder />
          <h1 className="truncate">{knowledgeBases.active?.name ?? APP_NAME}</h1>
          <Button
            variant="outline"
            size="icon-lg"
            className="new-chat ml-auto"
            title="New chat"
            aria-label="New chat"
            disabled={!chat.messages.length || chat.running}
            onClick={chat.reset}
          >
            <SquarePen />
          </Button>
          <Button
            className="mobile"
            variant="ghost"
            size="icon-lg"
            aria-label="Documents"
            onClick={() => setPanel("files")}
          >
            <Files />
          </Button>
        </header>
        <ChatPanel
          key={knowledgeBaseId}
          chat={chat}
          ready={files.ready}
          hasKnowledgeBase={!!knowledgeBaseId}
          processing={files.processing}
          loading={knowledgeBases.isLoading || files.isLoading}
          error={!!(files.error || (!knowledgeBaseId && knowledgeBases.error))}
          onRetry={knowledgeBaseId ? files.reload : knowledgeBases.reload}
          onStart={knowledgeBaseId ? chooseFiles : openCreate}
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
          <SheetContent side={panel === "knowledge-bases" ? "left" : "right"} aria-describedby={undefined}>
            <SheetTitle className="sr-only">
              {panel === "knowledge-bases" ? "Knowledge Bases" : "Documents"}
            </SheetTitle>
            {panel === "knowledge-bases" ? sidebar : documents}
          </SheetContent>
        )}
      </Sheet>
      <CreateKnowledgeBaseDialog
        open={creating}
        onClose={() => setCreating(false)}
        create={knowledgeBases.create}
      />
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
