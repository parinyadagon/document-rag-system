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
  { label: "Summarize the key points", icon: FileText },
  { label: "Explain the main concepts", icon: Lightbulb },
  { label: "What examples are there?", icon: CodeXml },
];

type Props = {
  chat: ReturnType<typeof useQuestions>;
  ready: number;
  loading: boolean;
  hasKnowledgeBase: boolean;
  processing: boolean;
  error: boolean;
  onRetry: () => void;
  onStart: () => void;
};

function Welcome({ ready, loading, hasKnowledgeBase, processing, error, onRetry, onStart }: Props) {
  if (loading) return <Skeleton className="m-auto h-40 w-2/3" />;

  let title = "What would you like to know?";
  let description = `Get answers from ${ready} ${ready === 1 ? "file" : "files"} in this knowledge base.`;
  if (!ready) {
    title = hasKnowledgeBase ? "Upload a file to get started" : "Create your first knowledge base";
    description = hasKnowledgeBase
      ? "Choose Markdown files (.md) from your computer."
      : "Name your knowledge base, then add the files you want to search.";
    if (processing) {
      title = "Preparing your files";
      description = "You can ask questions as soon as a file is ready.";
    }
    if (error) {
      title = "Couldn’t load your workspace";
      description = "Check your connection and try again.";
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
        <Button onClick={onRetry}>Try again</Button>
      ) : (
        !processing && (
          <Button size="lg" onClick={onStart}>
            {hasKnowledgeBase ? <CloudUpload data-icon="inline-start" /> : <Plus data-icon="inline-start" />}
            {hasKnowledgeBase ? "Upload files" : "Create knowledge base"}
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
              aria-label="Question"
              minRows={1}
              maxRows={6}
              disabled={!ready}
              placeholder={ready ? "Ask about your documents…" : "Waiting for a file to be ready…"}
            />
            <div className="flex items-center justify-between gap-3">
              <span className="scope">
                <Layers />
                {ready} {ready === 1 ? "file" : "files"} ready
              </span>
              <ComposerPrimitive.Send asChild>
                <Button className="send" size="icon-lg" aria-label="Send question">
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
