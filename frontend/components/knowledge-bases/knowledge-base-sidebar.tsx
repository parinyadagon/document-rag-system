import { Folder, Layers, Plus } from "lucide-react";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import type { useKnowledgeBases } from "@/hooks/use-knowledge-bases";
import { APP_NAME } from "@/lib/app-name";

type Props = {
  state: ReturnType<typeof useKnowledgeBases>;
  onSelect: (id: string) => void;
  onCreate: () => void;
};

export function KnowledgeBaseSidebar({ state, onSelect, onCreate }: Props) {
  return (
    <aside className="knowledge-bases" aria-label="Knowledge Bases">
      <div className="brand">
        <Layers />
        {APP_NAME}
      </div>
      <Button className="create" onClick={onCreate} disabled={state.isLoading}>
        <Plus data-icon="inline-start" />
        Create knowledge base
      </Button>
      <h2 className="mb-1.5 px-4 text-xs font-medium text-muted-foreground">Knowledge Bases</h2>
      <nav className="flex min-h-0 flex-col gap-0.5 overflow-auto px-2 pb-4">
        {state.isLoading && <Skeleton className="h-9" />}
        {state.error && (
          <Alert variant="destructive">
            <AlertDescription>Couldn’t load knowledge bases.</AlertDescription>
            <Button variant="outline" onClick={state.reload}>
              Try again
            </Button>
          </Alert>
        )}
        {state.knowledgeBases.map((knowledgeBase) => (
          <Button
            key={knowledgeBase.id}
            variant="ghost"
            className="knowledge-base"
            aria-current={state.active?.id === knowledgeBase.id}
            title={knowledgeBase.name}
            onClick={() => onSelect(knowledgeBase.id)}
          >
            <Folder data-icon="inline-start" />
            <span className="truncate">{knowledgeBase.name}</span>
          </Button>
        ))}
      </nav>
    </aside>
  );
}
