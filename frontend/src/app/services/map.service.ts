import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, of } from 'rxjs';
import { catchError, map, shareReplay } from 'rxjs/operators';
import { environment } from '../../environments/environment';

export interface GeoPoint {
  latitude: number;
  longitude: number;
  displayName: string;
}

/** A pin for the map component. */
export interface MapPoint {
  lat: number;
  lng: number;
  title: string;
  subtitle?: string;
  /** Marker colour: upcoming/ongoing trips, completed, cancelled, or a plain place. */
  kind?: 'upcoming' | 'ongoing' | 'completed' | 'cancelled' | 'place';
  /** Router link opened from the popup, e.g. /trips/123 */
  link?: string;
}

const CACHE_KEY = 'geocodeCache.v1';

/** Geocodes place names through the gateway, caching results in memory and localStorage. */
@Injectable({
  providedIn: 'root'
})
export class MapService {
  private apiUrl = `${environment.apiUrl}/api/v1/map`;
  private inFlight = new Map<string, Observable<GeoPoint | null>>();
  private cache: Record<string, GeoPoint | null> = this.loadCache();

  constructor(private http: HttpClient) { }

  /** Best match for a place name, or null when it can't be found (or geocoding is down). */
  geocode(query: string): Observable<GeoPoint | null> {
    const key = query.trim().toLowerCase();
    if (!key) return of(null);
    if (key in this.cache) return of(this.cache[key]);

    let request = this.inFlight.get(key);
    if (!request) {
      request = this.http.get<{ results: GeoPoint[] }>(`${this.apiUrl}/geocode`, { params: { q: query.trim() } }).pipe(
        map(response => {
          const best = response.results?.[0] ?? null;
          this.remember(key, best);
          return best;
        }),
        // A failed lookup is not cached, so it is retried next time.
        catchError(() => of(null)),
        shareReplay(1)
      );
      this.inFlight.set(key, request);
      request.subscribe({ complete: () => this.inFlight.delete(key) });
    }
    return request;
  }

  private remember(key: string, point: GeoPoint | null): void {
    this.cache[key] = point;
    try {
      localStorage.setItem(CACHE_KEY, JSON.stringify(this.cache));
    } catch {
      // Storage full or unavailable: the in-memory cache still works.
    }
  }

  private loadCache(): Record<string, GeoPoint | null> {
    try {
      return JSON.parse(localStorage.getItem(CACHE_KEY) || '{}');
    } catch {
      return {};
    }
  }
}
