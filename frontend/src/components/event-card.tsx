import { Card, CardContent } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import type { Event } from "@/types/event"

export function EventCard({ event }: { event: Event }) {
  return (
    <Card>
      <CardContent className="p-4 space-y-2">
        <div className="flex items-center justify-between">
          <Badge variant="secondary">{event.Type}</Badge>
          <span className="text-xs text-muted-foreground">
            {new Date(event.Timestamp).toLocaleString()}
          </span>
        </div>

        <div className="text-sm text-muted-foreground">
          {event.Source}
        </div>

        <pre className="text-xs bg-muted p-2 rounded">
          {JSON.stringify(event.Payload, null, 2)}
        </pre>
      </CardContent>
    </Card>
  )
}
