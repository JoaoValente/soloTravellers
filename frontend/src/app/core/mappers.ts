import type { Destination, Trip, DayItinerary, Activity } from '../services/trip.service';
import type { User } from '../services/user.service';
import type { Reservation } from '../services/booking.service';

// The Go services speak snake_case and wrap results in envelopes ({ trip }, { trips },
// { destinations }); the UI models are camelCase. These functions are the one place
// that translates between the two.

/* eslint-disable @typescript-eslint/no-explicit-any */

/** Adds whole days to an ISO date: addDays("2026-06-30", 1) -> "2026-07-01". */
export function addDays(isoDate: string, days: number): string {
  const date = new Date(`${isoDate}T00:00:00Z`);
  date.setUTCDate(date.getUTCDate() + days);
  return date.toISOString().slice(0, 10);
}

/** "2026-06-01T00:00:00Z" -> "2026-06-01". Go's zero time ("0001-01-01...") counts as empty. */
function toDateOnly(value?: string): string {
  return value && !value.startsWith('0001-') ? value.slice(0, 10) : '';
}

export function toUser(raw: any): User {
  return {
    id: raw.id,
    email: raw.email,
    firstName: raw.first_name ?? '',
    lastName: raw.last_name ?? '',
    profilePicture: raw.avatar || raw.profile_picture || '',
    bio: raw.bio ?? '',
    location: raw.location || raw.country || '',
    joinDate: toDateOnly(raw.created_at),
    preferences: {
      travelStyle: raw.preferences?.travel_style ?? [],
      budgetRange: raw.preferences?.budget_range ?? '',
      interests: raw.preferences?.interests ?? raw.interests ?? []
    },
    stats: {
      tripsCount: raw.stats?.trips_count ?? 0,
      countriesVisited: raw.stats?.countries_visited ?? 0,
      milesTraversed: raw.stats?.miles_traversed ?? 0,
      connectionsCount: raw.stats?.connections_count ?? 0,
      matchesCount: raw.stats?.matches_count ?? 0,
      rating: raw.stats?.rating ?? 0
    }
  };
}

/** Partial<User> (UI) -> profile update body (API). Only sends what was provided. */
export function toProfileUpdate(user: Partial<User>): Record<string, unknown> {
  const body: Record<string, unknown> = {};
  if (user.firstName !== undefined) body['first_name'] = user.firstName;
  if (user.lastName !== undefined) body['last_name'] = user.lastName;
  if (user.bio !== undefined) body['bio'] = user.bio;
  if (user.location !== undefined) body['location'] = user.location;
  if (user.profilePicture !== undefined) body['avatar'] = user.profilePicture;
  if (user.preferences) {
    body['preferences'] = {
      travel_style: user.preferences.travelStyle,
      budget_range: user.preferences.budgetRange,
      interests: user.preferences.interests
    };
  }
  return body;
}

function toTripStatus(raw: any): Trip['status'] {
  if (raw.status === 'cancelled') return 'cancelled';
  if (raw.status === 'completed') return 'completed';

  const today = new Date().toISOString().slice(0, 10);
  const start = toDateOnly(raw.start_date);
  const end = toDateOnly(raw.end_date);
  if (end && end < today) return 'completed';
  if (start && start <= today) return 'ongoing';
  return 'upcoming';
}

function toItinerary(items: any[] | null | undefined, startDate: string): DayItinerary[] {
  const days = new Map<number, Activity[]>();
  for (const item of items ?? []) {
    const activity: Activity = {
      id: item.id,
      name: item.title,
      description: item.description ?? '',
      time: item.time ?? '',
      duration: item.duration ?? 0,
      location: item.location?.address || item.location?.city || '',
      category: item.category ?? '',
      cost: item.cost ?? 0
    };
    days.set(item.day, [...(days.get(item.day) ?? []), activity]);
  }
  return [...days.entries()]
    .sort(([a], [b]) => a - b)
    .map(([day, activities]) => ({
      day,
      date: startDate ? addDays(startDate, day - 1) : '',
      // Items without a time keep their insertion order, after the timed ones.
      activities: [...activities].sort((a, b) => (a.time || '99:99').localeCompare(b.time || '99:99'))
    }));
}

export function toTrip(raw: any): Trip {
  const startDate = toDateOnly(raw.start_date);
  const itinerary = toItinerary(raw.itinerary, startDate);
  return {
    id: raw.id,
    title: raw.title,
    destination: raw.destination,
    startDate,
    endDate: toDateOnly(raw.end_date),
    status: toTripStatus(raw),
    storedStatus: raw.status ?? 'planning',
    description: raw.description ?? '',
    budget: raw.budget ?? 0,
    currency: raw.currency || 'USD',
    interests: raw.interests ?? [],
    travelStyle: raw.travel_style ?? '',
    type: raw.type ?? 'manual',
    imageUrl: '',
    activities: itinerary.flatMap(d => d.activities),
    itinerary,
    metadata: raw.metadata ?? {},
    createdAt: raw.created_at ?? ''
  };
}

export function toDestination(raw: any): Destination {
  return {
    id: raw.id,
    name: raw.name,
    country: raw.country,
    region: raw.region ?? '',
    description: raw.description ?? '',
    imageUrl: raw.image_url ?? '',
    rating: raw.rating ?? 0,
    reviewCount: raw.review_count ?? 0,
    priceRange: raw.daily_budget ? `From $${Math.round(raw.daily_budget)}/day` : '',
    categories: raw.categories ?? [],
    popular: !!raw.popular,
    trending: !!raw.trending,
    latitude: raw.location?.latitude || undefined,
    longitude: raw.location?.longitude || undefined
  };
}

const ZERO_OBJECT_ID = '000000000000000000000000';

export function toReservation(raw: any): Reservation {
  const when: string = raw.reservation_time && !raw.reservation_time.startsWith('0001-') ? raw.reservation_time : '';
  return {
    id: raw.id,
    tripId: raw.trip_id && raw.trip_id !== ZERO_OBJECT_ID ? raw.trip_id : '',
    type: raw.type === 'restaurant' ? 'restaurant' : 'hotel',
    name: raw.name || (raw.type === 'restaurant' ? 'Restaurant' : 'Hotel'),
    address: raw.location?.address ?? '',
    city: raw.location?.city ?? '',
    checkIn: toDateOnly(raw.check_in),
    checkOut: toDateOnly(raw.check_out),
    // Stored as UTC wall-clock time, so read it back without a timezone shift.
    date: when ? when.slice(0, 10) : '',
    time: when ? when.slice(11, 16) : '',
    guests: raw.guests ?? 1,
    rooms: raw.rooms ?? 0,
    totalCost: raw.total_cost ?? 0,
    currency: raw.currency || 'USD',
    status: raw.status ?? 'pending',
    confirmationNumber: raw.confirmation_number ?? '',
    specialRequests: raw.special_requests ?? '',
    createdAt: raw.created_at ?? ''
  };
}
