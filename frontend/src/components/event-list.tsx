import { useEffect, useState } from "react"
import { getEvents } from "@/api/events"
import { EventCard } from "./event-card"
import type { Event } from "@/types/event"

export function EventList() {
  const [events, setEvents] = useState<Event[]>([])

  useEffect(() => {
    getEvents().then(setEvents)
  }, [])

  return (
    <div className="space-y-4">
      {events.map((event, key) => (
        <EventCard key={key} event={event} />
      ))}
    </div>
  )
}
