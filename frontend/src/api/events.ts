import type { Event } from "@/types/event"

export async function getEvents(): Promise<Event[]> {
  const res = await fetch("/api/events")
  if (!res.ok) throw new Error("failed to fetch events")
  return res.json()
}
