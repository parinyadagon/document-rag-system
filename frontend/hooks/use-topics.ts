import { useState } from "react";
import useSWR from "swr";
import { createTopic, getTopics, topicsUrl } from "@/lib/api";

export function useTopics() {
  const [selectedId, select] = useState<string>();
  const { data: topics = [], error, isLoading, mutate } = useSWR(topicsUrl, getTopics);
  const active = topics.find((topic) => topic.id === selectedId) ?? topics[0];

  async function create(name: string) {
    const topic = await createTopic(name);
    await mutate((previous = []) => [topic, ...previous.filter((item) => item.id !== topic.id)], {
      revalidate: false,
    });
    select(topic.id);
  }

  return { topics, active, select, create, isLoading, error, reload: () => mutate() };
}
