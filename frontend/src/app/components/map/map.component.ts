import { Component, Input, OnInit, OnDestroy, ElementRef, ViewChild, AfterViewInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import * as L from 'leaflet';
import { MapService, MapMarker, MapRoute, UserMapData, MapConfig } from '../../services/map.service';

@Component({
  selector: 'app-map',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div class="map-container" [style.height]="height">
      <div #mapElement class="map-element" [style.height]="height"></div>
      
      <!-- Loading overlay -->
      <div class="map-loading-overlay" *ngIf="loading">
        <div class="d-flex flex-column align-items-center justify-content-center h-100">
          <div class="spinner-border text-primary mb-3" role="status"></div>
          <p class="text-muted">Loading map...</p>
        </div>
      </div>
      
      <!-- Error overlay -->
      <div class="map-error-overlay" *ngIf="error">
        <div class="d-flex flex-column align-items-center justify-content-center h-100">
          <i class="fas fa-exclamation-triangle fa-3x text-warning mb-3"></i>
          <p class="text-muted">{{ error }}</p>
          <button class="btn btn-outline-primary btn-sm" (click)="retryMapInit()">
            <i class="fas fa-refresh me-1"></i>Retry
          </button>
        </div>
      </div>
    </div>
  `,
  styles: [`
    .map-container {
      position: relative;
      border-radius: 15px;
      overflow: hidden;
      box-shadow: 0 8px 25px rgba(0, 0, 0, 0.1);
      width: 100%;
      height: 100%;
    }
    
    .map-element {
      width: 100%;
      height: 100%;
      z-index: 1;
      border-radius: 15px;
    }
    
    .map-loading-overlay,
    .map-error-overlay {
      position: absolute;
      top: 0;
      left: 0;
      right: 0;
      bottom: 0;
      background: rgba(255, 255, 255, 0.9);
      z-index: 2;
      border-radius: 15px;
    }
    
    /* Ensure proper Leaflet styling */
    :host ::ng-deep .leaflet-container {
      border-radius: 15px;
    }
    
    /* Fix for default marker icons */
    :host ::ng-deep .leaflet-marker-icon {
      margin-left: -12px !important;
      margin-top: -41px !important;
    }
    
    :host ::ng-deep .leaflet-control-attribution {
      font-size: 10px;
    }
    
    /* Remove any potential white overlays */
    :host ::ng-deep .leaflet-pane,
    :host ::ng-deep .leaflet-tile-pane,
    :host ::ng-deep .leaflet-overlay-pane {
      background: transparent !important;
    }
    
    /* Ensure tiles load properly */
    :host ::ng-deep .leaflet-tile {
      pointer-events: auto;
    }
  `]
})
export class MapComponent implements OnInit, AfterViewInit, OnDestroy {
  @ViewChild('mapElement', { static: true }) mapElement!: ElementRef;
  
  @Input() height: string = '400px';
  @Input() showUserTrips: boolean = true;
  @Input() showCountriesVisited: boolean = false;
  @Input() tripId?: string;
  @Input() initialCenter?: { lat: number; lng: number };
  @Input() initialZoom?: number;

  map?: L.Map;
  loading = true;
  error?: string;
  markers: L.Marker[] = [];
  routes: L.Polyline[] = [];

  constructor(private mapService: MapService) {}

  ngOnInit(): void {
    // Fix for default marker icons
    this.fixDefaultMarkerIcons();
  }

  ngAfterViewInit(): void {
    // Use a longer timeout to ensure DOM is ready
    setTimeout(() => {
      this.initializeMap();
    }, 500);
  }

  ngOnDestroy(): void {
    if (this.map) {
      this.map.remove();
    }
  }

  private fixDefaultMarkerIcons(): void {
    // Fix for Leaflet default marker icons in Angular
    const iconDefault = L.icon({
      iconUrl: 'https://raw.githubusercontent.com/pointhi/leaflet-color-markers/master/img/marker-icon-blue.png',
      shadowUrl: 'https://cdnjs.cloudflare.com/ajax/libs/leaflet/0.7.7/images/marker-shadow.png',
      iconSize: [25, 41],
      iconAnchor: [12, 41],
      popupAnchor: [1, -34],
      shadowSize: [41, 41]
    });
    L.Marker.prototype.options.icon = iconDefault;
  }

  private initializeMap(): void {
    this.loading = true;
    this.error = undefined;

    try {
      // Ensure container is visible and has dimensions
      const container = this.mapElement.nativeElement;
      if (!container || container.offsetWidth === 0 || container.offsetHeight === 0) {
        setTimeout(() => this.initializeMap(), 100);
        return;
      }

      // Initialize map with better options
      this.map = L.map(container, {
        center: this.initialCenter || [20, 0],
        zoom: this.initialZoom || 2,
        zoomControl: true,
        attributionControl: true,
        preferCanvas: false,
        renderer: L.svg()
      });

      // Load map configuration
      this.mapService.getMapConfig().subscribe({
        next: (config) => {
          this.setupTileLayer(config);
          this.loadMapData();
        },
        error: (error) => {
          console.error('Failed to load map config:', error);
          this.setupDefaultTileLayer();
          this.loadMapData();
        }
      });

    } catch (error) {
      console.error('Error initializing map:', error);
      this.error = 'Failed to initialize map';
      this.loading = false;
    }
  }

  private setupTileLayer(config: MapConfig): void {
    if (!this.map) return;

    const tileLayer = L.tileLayer(config.defaultTileServer.url, {
      attribution: config.defaultTileServer.attribution,
      maxZoom: config.defaultTileServer.maxZoom,
      minZoom: config.defaultTileServer.minZoom
    });

    tileLayer.addTo(this.map);
  }

  private setupDefaultTileLayer(): void {
    if (!this.map) return;

    const tileLayer = L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
      attribution: '© OpenStreetMap contributors',
      maxZoom: 19,
      minZoom: 1
    });

    tileLayer.addTo(this.map);
  }

  private loadMapData(): void {
    if (this.tripId) {
      // Load specific trip data
      this.mapService.getTripMapData(this.tripId).subscribe({
        next: (tripData) => {
          this.displayTripData(tripData);
          this.loading = false;
        },
        error: (error) => {
          console.error('Failed to load trip map data:', error);
          this.loadMockData();
        }
      });
    } else if (this.showUserTrips) {
      // Load user overview data
      this.mapService.getUserMapOverview().subscribe({
        next: (userData) => {
          this.displayUserData(userData);
          if (this.showCountriesVisited) {
            this.addCountriesVisitedOverlays();
          }
          this.loading = false;
        },
        error: (error) => {
          console.error('Failed to load user map data:', error);
          this.loadMockData();
        }
      });
    } else {
      this.loading = false;
    }
  }

  private loadMockData(): void {
    const mockData = this.mapService.getMockUserMapData();
    this.displayUserData(mockData);
    if (this.showCountriesVisited) {
      this.addCountriesVisitedOverlays();
    }
    this.loading = false;
  }

  private displayTripData(tripData: any): void {
    if (!this.map || !tripData.data) return;

    const data = tripData.data;
    
    // Clear existing markers and routes
    this.clearMap();

    // Add markers
    if (data.markers) {
      data.markers.forEach((marker: MapMarker) => {
        this.addMarker(marker);
      });
    }

    // Add routes
    if (data.routes) {
      data.routes.forEach((route: MapRoute) => {
        this.addRoute(route);
      });
    }

    // Fit map to bounds if available
    if (data.bounds) {
      this.fitToBounds(data.bounds);
    }
  }

  private displayUserData(userData: any): void {
    if (!this.map || !userData.data) return;

    const data = userData.data;
    
    // Clear existing markers and routes
    this.clearMap();

    // Add markers from overview
    if (data.overview && data.overview.markers) {
      data.overview.markers.forEach((marker: MapMarker) => {
        this.addMarker(marker);
      });
    }

    // Add routes from overview
    if (data.overview && data.overview.routes) {
      data.overview.routes.forEach((route: MapRoute) => {
        this.addRoute(route);
      });
    }

    // Set center and zoom
    if (data.overview && data.overview.center) {
      this.map.setView([data.overview.center.latitude, data.overview.center.longitude], data.overview.zoom || 3);
    }
  }

  private addMarker(markerData: MapMarker): void {
    if (!this.map) return;

    const icon = this.createMarkerIcon(markerData);
    
    const marker = L.marker([markerData.location.latitude, markerData.location.longitude], { icon })
      .addTo(this.map);

    // Add popup
    const popupContent = `
      <div class="marker-popup">
        <h6 class="mb-1">${markerData.title}</h6>
        <p class="mb-1 small text-muted">${markerData.type} • ${markerData.status}</p>
        ${markerData.description ? `<p class="small">${markerData.description}</p>` : ''}
      </div>
    `;
    marker.bindPopup(popupContent);

    this.markers.push(marker);
  }

  private addRoute(routeData: MapRoute): void {
    if (!this.map) return;

    const points: L.LatLngExpression[] = [
      [routeData.startPoint.latitude, routeData.startPoint.longitude],
      [routeData.endPoint.latitude, routeData.endPoint.longitude]
    ];

    // Add waypoints if available
    if (routeData.waypoints) {
      routeData.waypoints.forEach((waypoint, index) => {
        points.splice(index + 1, 0, [waypoint.latitude, waypoint.longitude]);
      });
    }

    const route = L.polyline(points, {
      color: routeData.color,
      weight: routeData.weight || 3,
      opacity: 0.8
    }).addTo(this.map);

    // Add popup to route
    const popupContent = `
      <div class="route-popup">
        <h6 class="mb-1">${routeData.name}</h6>
        <p class="small text-muted">${routeData.type}</p>
        ${routeData.distance ? `<p class="small">Distance: ${routeData.distance}km</p>` : ''}
        ${routeData.duration ? `<p class="small">Duration: ${routeData.duration}min</p>` : ''}
      </div>
    `;
    route.bindPopup(popupContent);

    this.routes.push(route);
  }

  private createMarkerIcon(markerData: MapMarker): L.Icon {
    let iconUrl = 'https://raw.githubusercontent.com/pointhi/leaflet-color-markers/master/img/marker-icon-blue.png';
    
    // Choose icon color based on status
    switch (markerData.status) {
      case 'completed':
        iconUrl = 'https://raw.githubusercontent.com/pointhi/leaflet-color-markers/master/img/marker-icon-green.png';
        break;
      case 'active':
        iconUrl = 'https://raw.githubusercontent.com/pointhi/leaflet-color-markers/master/img/marker-icon-blue.png';
        break;
      case 'planned':
        iconUrl = 'https://raw.githubusercontent.com/pointhi/leaflet-color-markers/master/img/marker-icon-orange.png';
        break;
      case 'cancelled':
        iconUrl = 'https://raw.githubusercontent.com/pointhi/leaflet-color-markers/master/img/marker-icon-red.png';
        break;
    }

    return L.icon({
      iconUrl: iconUrl,
      shadowUrl: 'https://cdnjs.cloudflare.com/ajax/libs/leaflet/0.7.7/images/marker-shadow.png',
      iconSize: [25, 41],
      iconAnchor: [12, 41],
      popupAnchor: [1, -34],
      shadowSize: [41, 41]
    });
  }

  private clearMap(): void {
    // Remove existing markers
    this.markers.forEach(marker => {
      if (this.map) {
        this.map.removeLayer(marker);
      }
    });
    this.markers = [];

    // Remove existing routes
    this.routes.forEach(route => {
      if (this.map) {
        this.map.removeLayer(route);
      }
    });
    this.routes = [];
  }

  private fitToBounds(bounds: any): void {
    if (!this.map) return;

    const leafletBounds = L.latLngBounds(
      [bounds.southWest.latitude, bounds.southWest.longitude],
      [bounds.northEast.latitude, bounds.northEast.longitude]
    );

    this.map.fitBounds(leafletBounds, { padding: [20, 20] });
  }

  // Public methods for external control
  public addCustomMarker(lat: number, lng: number, title: string, color: string = '#007bff'): void {
    if (!this.map) return;

    const marker = L.marker([lat, lng])
      .addTo(this.map)
      .bindPopup(title);
    
    this.markers.push(marker);
  }

  public setCenter(lat: number, lng: number, zoom: number = 10): void {
    if (!this.map) return;
    this.map.setView([lat, lng], zoom);
  }

  public fitToMarkers(): void {
    if (!this.map || this.markers.length === 0) return;

    const group = new L.FeatureGroup(this.markers);
    this.map.fitBounds(group.getBounds().pad(0.1));
  }

  public retryMapInit(): void {
    this.initializeMap();
  }

  private addCountriesVisitedOverlays(): void {
    if (!this.map) return;

    // Mock countries visited data - in production this would come from the backend
    const countriesVisited = [
      { name: 'France', lat: 46.2276, lng: 2.2137, color: '#28a745' },
      { name: 'Japan', lat: 36.2048, lng: 138.2529, color: '#007bff' },
      { name: 'United States', lat: 37.0902, lng: -95.7129, color: '#ffc107' },
      { name: 'Spain', lat: 40.4637, lng: -3.7492, color: '#17a2b8' },
      { name: 'Italy', lat: 41.8719, lng: 12.5674, color: '#dc3545' }
    ];

    // Add country bookmarks as circle markers
    countriesVisited.forEach(country => {
      const circleMarker = L.circleMarker([country.lat, country.lng], {
        radius: 8,
        fillColor: country.color,
        color: '#fff',
        weight: 2,
        opacity: 0.8,
        fillOpacity: 0.6
      });

      circleMarker.bindPopup(`
        <div class="text-center">
          <h6 class="mb-1">${country.name}</h6>
          <small class="text-muted">Country Visited</small>
        </div>
      `);

      circleMarker.addTo(this.map!);
    });
  }
}
