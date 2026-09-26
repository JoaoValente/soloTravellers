import type { Destination, Trip, DayItinerary, Activity } from '../services/trip.service';
import type { User } from '../services/user.service';

// The Go services speak snake_case and wrap results in envelopes ({ trip }, { trips },
// { destinations }); the UI models are camelCase. These functions are the one place
// that translates between the two.

/* eslint-disable @typescript-eslint/no-explicit-any */

/** "2026-06-01T00:00:00Z" -> "2026-06-01" */
function toDateOnly(value?: string): string {
  return value ? value.slice(0, 10) : '';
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
    joinDate: raw.join_date ?? '',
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

function toItinerary(items: any[] | null | undefined): DayItinerary[] {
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
    .map(([day, activities]) => ({ day, date: '', activities }));
}

export function toTrip(raw: any): Trip {
  const itinerary = toItinerary(raw.itinerary);
  return {
    id: raw.id,
    title: raw.title,
    destination: raw.destination,
    startDate: toDateOnly(raw.start_date),
    endDate: toDateOnly(raw.end_date),
    status: toTripStatus(raw),
    description: raw.description ?? '',
    budget: raw.budget ?? 0,
    imageUrl: '',
    activities: itinerary.flatMap(d => d.activities),
    itinerary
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
    trending: !!raw.trending
  };
}
