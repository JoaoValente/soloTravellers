import type { Trip } from '../services/trip.service';

export const STATUS_LABEL: Record<Trip['status'], string> = {
  upcoming: 'Upcoming',
  ongoing: 'Happening now',
  completed: 'Completed',
  cancelled: 'Cancelled'
};

export const STATUS_BADGE: Record<Trip['status'], string> = {
  upcoming: 'bg-primary',
  ongoing: 'bg-success',
  completed: 'bg-secondary',
  cancelled: 'bg-danger'
};

/** Length of the trip in days, counting both the first and last day. */
export function tripDays(trip: Pick<Trip, 'startDate' | 'endDate'>): number {
  if (!trip.startDate || !trip.endDate) return 0;
  const ms = Date.parse(`${trip.endDate}T00:00:00Z`) - Date.parse(`${trip.startDate}T00:00:00Z`);
  return Math.max(1, Math.round(ms / 86_400_000) + 1);
}

/** Whole days from today until the trip starts (negative once it has started). */
export function daysUntil(isoDate: string): number {
  const today = new Date().toISOString().slice(0, 10);
  return Math.round((Date.parse(`${isoDate}T00:00:00Z`) - Date.parse(`${today}T00:00:00Z`)) / 86_400_000);
}

/** Upcoming and ongoing trips first (soonest first), then the rest (most recent first). */
export function sortTrips(trips: Trip[]): Trip[] {
  const active = (t: Trip) => t.status === 'upcoming' || t.status === 'ongoing';
  return [...trips].sort((a, b) => {
    if (active(a) !== active(b)) return active(a) ? -1 : 1;
    return active(a) ? a.startDate.localeCompare(b.startDate) : b.startDate.localeCompare(a.startDate);
  });
}
