import { useState } from "react";
import useSWR, { useSWRConfig } from "swr";
import { documentsUrl, getDocuments, uploadDocument } from "@/lib/api";

type UploadState = { pending: string[]; errors: string[] };

function validate(file: File) {
  if (!/\.md$/i.test(file.name)) return "Only .md files are supported.";
  if (!file.size) return "The file is empty.";
  if (file.size > 1024 * 1024) return "The file exceeds 1 MiB.";
}

export function useDocuments(knowledgeBaseId?: string) {
  const [uploads, setUploads] = useState<Record<string, UploadState>>({});
  const { mutate } = useSWRConfig();
  const url = knowledgeBaseId ? documentsUrl(knowledgeBaseId) : null;
  const batch = knowledgeBaseId ? uploads[knowledgeBaseId] : undefined;
  const uploading = !!batch?.pending.length;
  const {
    data = [],
    isLoading,
    isValidating,
    error,
  } = useSWR(url, getDocuments, {
    revalidateOnFocus: false,
    refreshInterval: (files) =>
      !uploading && files?.some((file) => file.status === "processing") ? 5000 : 0,
  });
  const ready = data.filter((file) => file.status === "ready").length;
  const processing = uploading || data.some((file) => file.status === "processing");

  async function upload(files: File[]) {
    if (!knowledgeBaseId || !url || uploading || !files.length) return;
    const errors: string[] = [];
    const names = files.map((file) => file.name);
    const progress = (index: number) => {
      const next = { pending: names.slice(index), errors: [...errors] };
      setUploads((previous) => ({ ...previous, [knowledgeBaseId]: next }));
    };

    progress(0);
    for (const [index, file] of files.entries()) {
      const reason = validate(file);
      if (reason) {
        errors.push(`${file.name} · ${reason}`);
        progress(index + 1);
        continue;
      }
      try {
        await uploadDocument(knowledgeBaseId, file);
      } catch (cause) {
        const message = cause instanceof Error ? cause.message : "Upload failed.";
        errors.push(`${file.name} · ${message}`);
      }
      progress(index + 1);
      // Refresh the original knowledge base even if the user switched during the upload.
      await mutate(url);
    }
  }

  return {
    data,
    ready,
    upload,
    uploading,
    processing,
    batch,
    error,
    isLoading,
    isValidating,
    reload: () => {
      if (url) void mutate(url);
    },
  };
}
