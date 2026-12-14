import { Folder, Layers, Plus } from "lucide-react";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import type { useTopics } from "@/hooks/use-topics";
import { APP_NAME } from "@/lib/app-name";

type Props = {
  state: ReturnType<typeof useTopics>;
  onSelect: (id: string) => void;
  onCreate: () => void;
};

export function TopicSidebar({ state, onSelect, onCreate }: Props) {
  return (
    <aside className="topics" aria-label="เรื่องของฉัน">
      <div className="brand">
        <Layers />
        {APP_NAME}
      </div>
      <Button className="create" onClick={onCreate} disabled={state.isLoading}>
        <Plus data-icon="inline-start" />
        สร้างเรื่อง
      </Button>
      <h2 className="mb-1.5 px-4 text-xs font-medium text-muted-foreground">เรื่องของฉัน</h2>
      <nav className="flex min-h-0 flex-col gap-0.5 overflow-auto px-2 pb-4">
        {state.isLoading && <Skeleton className="h-9" />}
        {state.error && (
          <Alert variant="destructive">
            <AlertDescription>โหลดเรื่องไม่สำเร็จ</AlertDescription>
            <Button variant="outline" onClick={state.reload}>
              ลองอีกครั้ง
            </Button>
          </Alert>
        )}
        {state.topics.map((topic) => (
          <Button
            key={topic.id}
            variant="ghost"
            className="topic"
            aria-current={state.active?.id === topic.id}
            title={topic.name}
            onClick={() => onSelect(topic.id)}
          >
            <Folder data-icon="inline-start" />
            <span className="truncate">{topic.name}</span>
          </Button>
        ))}
      </nav>
    </aside>
  );
}
