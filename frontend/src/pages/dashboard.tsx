import { EventList } from "@/components/event-list"

export default function Dashboard() {
  return (
    <main className="w-full bg-background">
      <section className="w-full max-w-3xl mx-auto py-6 px-4">
        <h1 className="text-2xl font-semibold mb-6 text-center tracking-tight text-foreground">
          Edge Home Control
        </h1>

        <EventList />
      </section>
    </main>
  )
}
