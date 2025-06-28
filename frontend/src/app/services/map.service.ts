import { Injectable } from '@angular/core';
import { HttpClient, HttpHeaders } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../environments/environment';

export interface MapLocation {
  id?: string;
  name: string;
  latitude: number;
  longitude: number;
  country?: string;
  city?: string;
  description?: string;
}

export interface MapMarker {
  id: string;
  location: MapLocation;
  title: string;
  description?: string;
  type: 'trip' | 'hotel' | 'restaurant' | 'attraction';
  status: 'planned' | 'active' | 'completed' | 'cancelled';
  icon?: string;
  color: string;
  userId: string;
  tripId?: string;
}

export interface MapRoute {
  id: string;
  name: string;
  startPoint: MapLocation;
  endPoint: MapLocation;
  waypoints?: MapLocation[];
  color: string;
  weight: number;
  type: 'flight' | 'drive' | 'walk' | 'train';
  distance?: number;
  duration?: number;
  userId: string;
  tripId?: string;
}

export interface MapView {
  id: string;
  name: string;
  center: MapLocation;
  zoom: number;
  markers: MapMarker[];
  routes: MapRoute[];
  userId: string;
  tripId?: string;
  isPublic: boolean;
}

export interface MapConfig {
  defaultTileServer: {
    name: string;
    url: string;
    attribution: string;
    maxZoom: number;
    minZoom: number;
  };
  tileServers?: any[];
  defaultCenter: MapLocation;
  defaultZoom: number;
  maxBounds?: any;
}

export interface TripMapData {
  tripId: string;
  tripName: string;
  mapView: MapView;
  markers: MapMarker[];
  routes: MapRoute[];
  bounds?: {
    northEast: MapLocation;
    southWest: MapLocation;
  };
}

export interface UserMapData {
  userId: string;
  trips: TripMapData[];
  overview: MapView;
}

export interface GeocodingResult {
  displayName: string;
  latitude: number;
  longitude: number;
  boundingBox?: number[];
  type: string;
  importance: number;
}

@Injectable({
  providedIn: 'root'
})
export class MapService {
  private apiUrl = `${environment.apiUrl}/api/v1/map`;

  constructor(private http: HttpClient) { }

  private getHeaders(): HttpHeaders {
    const token = localStorage.getItem('authToken');
    const userId = localStorage.getItem('userId');
    return new HttpHeaders({
      'Content-Type': 'application/json',
      'Authorization': token ? `Bearer ${token}` : '',
      'X-User-ID': userId || 'mock-user-1'
    });
  }

  getMapConfig(): Observable<MapConfig> {
    return this.http.get<MapConfig>(`${this.apiUrl}/config`, { headers: this.getHeaders() });
  }

  geocodeLocation(query: string): Observable<GeocodingResult[]> {
    return this.http.get<GeocodingResult[]>(`${this.apiUrl}/geocode`, {
      headers: this.getHeaders(),
      params: { q: query }
    });
  }

  getTripMapData(tripId: string): Observable<TripMapData> {
    return this.http.get<TripMapData>(`${this.apiUrl}/trips/${tripId}`, { headers: this.getHeaders() });
  }

  getUserMapOverview(): Observable<UserMapData> {
    return this.http.get<UserMapData>(`${this.apiUrl}/overview`, { headers: this.getHeaders() });
  }

  createTripMap(tripId: string, tripName: string, destinations: string[]): Observable<TripMapData> {
    return this.http.post<TripMapData>(`${this.apiUrl}/trips`, {
      tripId,
      tripName,
      destinations
    }, { headers: this.getHeaders() });
  }

  updateMarker(markerId: string, marker: MapMarker): Observable<MapMarker> {
    return this.http.put<MapMarker>(`${this.apiUrl}/markers/${markerId}`, marker, { headers: this.getHeaders() });
  }

  // Mock data methods for fallback
  getMockMapConfig(): MapConfig {
    return {
      defaultTileServer: {
        name: 'OpenStreetMap',
        url: 'https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png',
        attribution: '© OpenStreetMap contributors',
        maxZoom: 19,
        minZoom: 1
      },
      defaultCenter: {
        name: 'World Center',
        latitude: 20.0,
        longitude: 0.0
      },
      defaultZoom: 2
    };
  }

  getMockUserMapData(): UserMapData {
    const mockMarkers: MapMarker[] = [
      {
        id: 'marker_paris',
        location: { name: 'Paris', latitude: 48.8566, longitude: 2.3522 },
        title: 'Paris',
        type: 'trip',
        status: 'completed',
        color: '#28a745',
        userId: 'mock-user-1',
        tripId: 'trip-1'
      },
      {
        id: 'marker_tokyo',
        location: { name: 'Tokyo', latitude: 35.6762, longitude: 139.6503 },
        title: 'Tokyo',
        type: 'trip',
        status: 'active',
        color: '#007bff',
        userId: 'mock-user-1',
        tripId: 'trip-2'
      },
      {
        id: 'marker_nyc',
        location: { name: 'New York', latitude: 40.7128, longitude: -74.0060 },
        title: 'New York',
        type: 'trip',
        status: 'planned',
        color: '#ffc107',
        userId: 'mock-user-1',
        tripId: 'trip-3'
      }
    ];

    const mockRoutes: MapRoute[] = [
      {
        id: 'route_1',
        name: 'Paris to Tokyo',
        startPoint: { name: 'Paris', latitude: 48.8566, longitude: 2.3522 },
        endPoint: { name: 'Tokyo', latitude: 35.6762, longitude: 139.6503 },
        color: '#007bff',
        weight: 3,
        type: 'flight',
        userId: 'mock-user-1'
      },
      {
        id: 'route_2',
        name: 'Tokyo to New York',
        startPoint: { name: 'Tokyo', latitude: 35.6762, longitude: 139.6503 },
        endPoint: { name: 'New York', latitude: 40.7128, longitude: -74.0060 },
        color: '#ffc107',
        weight: 3,
        type: 'flight',
        userId: 'mock-user-1'
      }
    ];

    return {
      userId: 'mock-user-1',
      trips: [],
      overview: {
        id: 'overview_mock',
        name: 'My Trips Overview',
        center: { name: 'Center', latitude: 40.0, longitude: 20.0 },
        zoom: 3,
        markers: mockMarkers,
        routes: mockRoutes,
        userId: 'mock-user-1',
        isPublic: false
      }
    };
  }
}
