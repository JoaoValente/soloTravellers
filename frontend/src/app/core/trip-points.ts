import { Observable, forkJoin, of } from 'rxjs';
import { map } from 'rxjs/operators';
import type { Trip } from '../services/trip.service';
import type { MapPoint, MapService } from '../services/map.service';

/** Geocodes each trip's destination and returns one map pin per trip that could be placed. */
export function tripPoints(trips: Trip[], mapService: MapService): Observable<MapPoint[]> {
  if (trips.length === 0) return of([]);
  return forkJoin(trips.map(trip => mapService.geocode(trip.destination))).pipe(
    map(results => results.flatMap((geo, i): MapPoint[] => {
      const trip = trips[i];
      return geo ? [{
        lat: geo.latitude,
        lng: geo.longitude,
        title: trip.title,
        subtitle: `${trip.destination} · ${trip.startDate} → ${trip.endDate}`,
        kind: trip.status,
        link: `/trips/${trip.id}`
      }] : [];
    }))
  );
}
