import { Component, OnInit, inject } from '@angular/core';
import { RouterLink } from '@angular/router';
import { Trip, TripService } from '../../services/trip.service';
import { MapPoint, MapService } from '../../services/map.service';
import { TripCardComponent } from '../../components/trip-card/trip-card.component';
import { MapComponent } from '../../components/map/map.component';
import { sortTrips } from '../../core/trip-display';
import { tripPoints } from '../../core/trip-points';

type Filter = 'all' | Trip['status'];

/** The signed-in user's trips, with filters and a map of where they go. */
@Component({
  selector: 'app-trips',
  imports: [RouterLink, TripCardComponent, MapComponent],
  templateUrl: './trips.component.html',
  styleUrl: './trips.component.css'
})
export class TripsComponent implements OnInit {
  private tripService = inject(TripService);
  private mapService = inject(MapService);

  trips: Trip[] = [];
  points: MapPoint[] = [];
  pointsLoaded = false;
  loading = true;
  loadError = '';
  filter: Filter = 'all';

  readonly filters: { value: Filter; label: string }[] = [
    { value: 'all', label: 'All' },
    { value: 'upcoming', label: 'Upcoming' },
    { value: 'ongoing', label: 'Happening now' },
    { value: 'completed', label: 'Completed' },
    { value: 'cancelled', label: 'Cancelled' }
  ];

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.loading = true;
    this.loadError = '';
    this.tripService.getTrips().subscribe({
      next: trips => {
        this.trips = sortTrips(trips);
        this.loading = false;
        tripPoints(this.trips, this.mapService).subscribe(points => {
          this.points = points;
          this.pointsLoaded = true;
        });
      },
      error: () => {
        this.loadError = 'Could not load your trips. Please try again.';
        this.loading = false;
      }
    });
  }

  get visibleTrips(): Trip[] {
    return this.filter === 'all' ? this.trips : this.trips.filter(t => t.status === this.filter);
  }

  count(filter: Filter): number {
    return filter === 'all' ? this.trips.length : this.trips.filter(t => t.status === filter).length;
  }
}
