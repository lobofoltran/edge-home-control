export interface Event {
  Type: string
  Source: string
  Timestamp: string
  Payload: Record<string, unknown>
}