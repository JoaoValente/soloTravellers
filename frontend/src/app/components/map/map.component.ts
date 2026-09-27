import {
  AfterViewInit, Component, ElementRef, Input, NgZone, OnChanges, OnDestroy, SimpleChanges, ViewChild
} from '@angular/core';
import { Router } from '@angular/router';
import * as L from 'leaflet';
import { MapPoint } from '../../services/map.service';

const COLORS: Record<NonNullable<MapPoint['kind']>, string> = {
  upcoming: '#0d6efd',
  ongoing: '#6f42c1',
  completed: '#198754',
  cancelled: '#dc3545',
  place: '#fd7e14'
};

/**
 * Leaflet map with OpenStreetMap tiles. Shows the given points as coloured pins,
 * optionally joined in order by a line, and zooms to fit them.
 */
@Component({
  selector: 'app-map',
  standalone: true,
  template: `<div #mapElement class="map-element" [style.height]="height"></div>`,
  styles: [`
    :host { display: block; }
    .map-element {
      width: 100%;
      border-radius: 15px;
      overflow: hidden;
      z-index: 1;
      box-shadow: 0 8px 25px rgba(0, 0, 0, 0.1);
    }
    :host ::ng-deep .leaflet-control-attribution { font-size: 10px; }
    :host ::ng-deep .map-popup-title { font-weight: 600; margin-bottom: 2px; }
    :host ::ng-deep .map-popup-subtitle { color: #6c757d; font-size: 12px; }
    :host ::ng-deep .map-popup-link { display: inline-block; margin-top: 4px; font-size: 12px; }
  `]
})
export class MapComponent implements AfterViewInit, OnChanges, OnDestroy {
  @ViewChild('mapElement', { static: true }) mapElement!: ElementRef<HTMLDivElement>;

  @Input() height = '400px';
  @Input() points: MapPoint[] = [];
  /** Join the points in order with a line (e.g. a day-by-day route). */
  @Input() connect = false;
  /** Used when there are no points. */
  @Input() center: { lat: number; lng: number } = { lat: 20, lng: 0 };
  @Input() zoom = 2;
  /** Zoom used when there is exactly one point. */
  @Input() singlePointZoom = 11;

  private map?: L.Map;
  private layer = L.layerGroup();
  private resizeObserver?: ResizeObserver;

  constructor(private router: Router, private zone: NgZone) {}

  ngAfterViewInit(): void {
    this.zone.runOutsideAngular(() => {
      this.map = L.map(this.mapElement.nativeElement, {
        center: [this.center.lat, this.center.lng],
        zoom: this.zoom,
        worldCopyJump: true
      });
      L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
        attribution: '© OpenStreetMap contributors',
        maxZoom: 19,
        minZoom: 1
      }).addTo(this.map);
      this.layer.addTo(this.map);

      // Leaflet measures its container once; re-measure when the layout changes.
      this.resizeObserver = new ResizeObserver(() => this.map?.invalidateSize());
      this.resizeObserver.observe(this.mapElement.nativeElement);
    });
    this.render();
  }

  ngOnChanges(changes: SimpleChanges): void {
    if (this.map && (changes['points'] || changes['connect'])) {
      this.render();
    }
  }

  ngOnDestroy(): void {
    this.resizeObserver?.disconnect();
    this.map?.remove();
  }

  private render(): void {
    const map = this.map;
    if (!map) return;

    this.zone.runOutsideAngular(() => {
      this.layer.clearLayers();
      const points = (this.points ?? []).filter(p => Number.isFinite(p.lat) && Number.isFinite(p.lng));

      if (this.connect && points.length > 1) {
        L.polyline(points.map(p => [p.lat, p.lng] as L.LatLngTuple), {
          color: '#6f42c1', weight: 3, opacity: 0.7, dashArray: '6 6'
        }).addTo(this.layer);
      }

      for (const point of points) {
        const color = COLORS[point.kind ?? 'place'];
        L.circleMarker([point.lat, point.lng], {
          radius: 9, color: '#fff', weight: 2, fillColor: color, fillOpacity: 0.9
        }).bindPopup(this.popup(point)).addTo(this.layer);
      }

      if (points.length === 1) {
        map.setView([points[0].lat, points[0].lng], this.singlePointZoom);
      } else if (points.length > 1) {
        map.fitBounds(L.latLngBounds(points.map(p => [p.lat, p.lng] as L.LatLngTuple)), { padding: [30, 30], maxZoom: 13 });
      } else {
        map.setView([this.center.lat, this.center.lng], this.zoom);
      }
    });
  }

  /** Popup built from DOM nodes: titles are user input and must not be parsed as HTML. */
  private popup(point: MapPoint): HTMLElement {
    const root = document.createElement('div');
    const title = document.createElement('div');
    title.className = 'map-popup-title';
    title.textContent = point.title;
    root.appendChild(title);

    if (point.subtitle) {
      const subtitle = document.createElement('div');
      subtitle.className = 'map-popup-subtitle';
      subtitle.textContent = point.subtitle;
      root.appendChild(subtitle);
    }

    if (point.link) {
      const link = document.createElement('a');
      link.className = 'map-popup-link';
      link.href = point.link;
      link.textContent = 'Open trip →';
      link.addEventListener('click', event => {
        event.preventDefault();
        this.zone.run(() => this.router.navigateByUrl(point.link!));
      });
      root.appendChild(link);
    }
    return root;
  }
}
