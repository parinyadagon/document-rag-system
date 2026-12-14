import { useState } from "react";
import useSWR from "swr";
import { createKnowledgeBase, getKnowledgeBases, knowledgeBasesUrl } from "@/lib/api";

export function useKnowledgeBases() {
  const [selectedId, select] = useState<string>();
  const { data: knowledgeBases = [], error, isLoading, mutate } = useSWR(
    knowledgeBasesUrl,
    getKnowledgeBases,
  );
  const active = knowledgeBases.find((base) => base.id === selectedId) ?? knowledgeBases[0];

  async function create(name: string) {
    const created = await createKnowledgeBase(name);
    await mutate(
      (previous = []) => [created, ...previous.filter((item) => item.id !== created.id)],
      { revalidate: false },
    );
    select(created.id);
  }

  return { knowledgeBases, active, select, create, isLoading, error, reload: () => mutate() };
}
