import { CloudUpload, FileText, RefreshCw } from "lucide-react";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import type { useDocuments } from "@/hooks/use-documents";

const statuses = {
  processing: "Processing",
  ready: "Ready",
  failed: "Processing failed",
  queued: "Queued",
};

function FileRow({ name, status }: { name: string; status: keyof typeof statuses }) {
  return (
    <Card size="sm" className="file">
      <CardHeader>
        <span className="file-icon">
          <FileText />
        </span>
        <CardTitle className="truncate" title={name}>
          {name}
        </CardTitle>
        <CardDescription data-status={status}>{statuses[status]}</CardDescription>
      </CardHeader>
    </Card>
  );
}

type Props = {
  files: ReturnType<typeof useDocuments>;
  hasKnowledgeBase: boolean;
  onUpload: () => void;
};

export function DocumentPanel({ files, hasKnowledgeBase, onUpload }: Props) {
  const { data, batch, uploading, isLoading, isValidating, reload } = files;
  return (
    <aside className="documents" aria-label="Knowledge base documents">
      <div className="document-heading">
        <h2>Documents</h2>
        <Badge variant="secondary">{data.length}</Badge>
        <Button
          variant="ghost"
          size="icon-lg"
          className="ml-auto"
          aria-label="Refresh documents"
          title="Refresh documents"
          onClick={reload}
          disabled={!hasKnowledgeBase || isValidating || uploading}
        >
          <RefreshCw className={isValidating ? "animate-spin" : ""} />
        </Button>
      </div>
      <Button className="upload" variant="outline" disabled={!hasKnowledgeBase || uploading} onClick={onUpload}>
        <CloudUpload />
        {uploading ? "Uploading…" : "Upload files"}
        <span>.md · Up to 1 MiB per file</span>
      </Button>
      <div className="flex flex-col gap-2 px-px py-3" aria-live="polite">
        {files.error && (
          <Alert variant="destructive">
            <AlertDescription>Couldn’t load documents. Refresh the list to try again.</AlertDescription>
          </Alert>
        )}
        {batch?.errors.map((error, index) => (
          <Alert key={index} variant="destructive">
            <AlertDescription className="break-anywhere">{error}</AlertDescription>
          </Alert>
        ))}
        {isLoading && <Skeleton className="h-16" />}
        {batch?.pending.map((name, index) => (
          <FileRow key={index} name={name} status={index ? "queued" : "processing"} />
        ))}
        {data.map((file) => (
          <FileRow key={file.id} name={file.original_name} status={file.status} />
        ))}
      </div>
    </aside>
  );
}
