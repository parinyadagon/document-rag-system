import { CloudUpload, FileText, RefreshCw } from "lucide-react";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import type { useDocuments } from "@/hooks/use-documents";

const statuses = {
  processing: "กำลังประมวลผล",
  ready: "พร้อมค้น",
  failed: "ประมวลผลไม่สำเร็จ",
  queued: "รออัปโหลด",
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
  hasTopic: boolean;
  onUpload: () => void;
};

export function DocumentPanel({ files, hasTopic, onUpload }: Props) {
  const { data, batch, uploading, isLoading, isValidating, reload } = files;
  return (
    <aside className="documents" aria-label="เอกสารในเรื่อง">
      <div className="document-heading">
        <h2>เอกสาร</h2>
        <Badge variant="secondary">{data.length}</Badge>
        <Button
          variant="ghost"
          size="icon-lg"
          className="ml-auto"
          aria-label="โหลดรายการเอกสารใหม่"
          title="โหลดรายการเอกสารใหม่"
          onClick={reload}
          disabled={!hasTopic || isValidating || uploading}
        >
          <RefreshCw className={isValidating ? "animate-spin" : ""} />
        </Button>
      </div>
      <Button className="upload" variant="outline" disabled={!hasTopic || uploading} onClick={onUpload}>
        <CloudUpload />
        {uploading ? "กำลังอัปโหลด…" : "อัปโหลดไฟล์"}
        <span>.md · สูงสุด 1 MiB ต่อไฟล์</span>
      </Button>
      <div className="flex flex-col gap-2 px-px py-3" aria-live="polite">
        {files.error && (
          <Alert variant="destructive">
            <AlertDescription>โหลดเอกสารไม่สำเร็จ ลองกดโหลดรายการใหม่</AlertDescription>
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
