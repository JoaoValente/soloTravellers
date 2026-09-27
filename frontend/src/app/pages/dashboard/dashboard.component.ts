import { Component, OnInit, inject } from '@angular/core';
import { RouterLink } from '@angular/router';
import { forkJoin, of } from 'rxjs';
import { catchError } from 'rxjs/operators';
import { UserService, User } from '../../services/user.service';
import { Trip, TripService, Destination } from '../../services/trip.service';
import { ImageService } from '../../services/image.service';
import { TripCardComponent } from '../../components/trip-card/trip-card.component';
import { ChatPanelService } from '../../core/chat-panel.service';
import { daysUntil, sortTrips } from '../../core/trip-display';

@Component({
  selector: 'app-dashboard',
  imports: [RouterLink, TripCardComponent],
  templateUrl: './dashboard.component.html',
  styleUrl: './dashboard.component.css'
})
export class DashboardComponent implements OnInit {
  private userService = inject(UserService);
  private tripService = inject(TripService);
  readonly imageService = inject(ImageService);
  readonly chat = inject(ChatPanelService);

  user: User | null = this.userService.getCurrentUser();
  trips: Trip[] = [];
  ideas: Destination[] = [];
  loading = true;
  loadError = '';

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.loading = true;
    this.loadError = '';
    forkJoin({
      user: this.userService.getProfile().pipe(catchError(() => of(this.user))),
      trips: this.tripService.getTrips(),
      // Inspiration is optional: the dashboard still works without it.
      destinations: this.tripService.getDestinations().pipe(catchError(() => of([] as Destination[])))
    }).subscribe({
      next: ({ user, trips, destinations }) => {
        this.user = user;
        this.trips = sortTrips(trips);
        const planned = new Set(trips.map(t => t.destination.toLowerCase()));
        this.ideas = destinations
          .filter(d => !planned.has(d.name.toLowerCase()) && ![...planned].some(p => p.startsWith(d.name.toLowerCase())))
          .sort((a, b) => Number(b.trending) - Number(a.trending) || b.rating - a.rating)
          .slice(0, 3);
        this.loading = false;
      },
      error: () => {
        this.loadError = 'Could not load your trips. Please try again.';
        this.loading = false;
      }
    });
  }

  get firstName(): string {
    return this.user?.firstName || 'traveller';
  }

  get profileImage(): string {
    return this.user?.profilePicture || this.imageService.getProfileImage();
  }

  get activeTrips(): Trip[] {
    return this.trips.filter(t => t.status === 'upcoming' || t.status === 'ongoing');
  }

  get nextTrip(): Trip | undefined {
    return this.trips.find(t => t.status === 'ongoing') ?? this.trips.find(t => t.status === 'upcoming');
  }

  get nextTripLabel(): string {
    const trip = this.nextTrip;
    if (!trip) return '';
    if (trip.status === 'ongoing') return 'Happening now';
    const n = daysUntil(trip.startDate);
    return n === 0 ? 'Starts today' : n === 1 ? 'Starts tomorrow' : `Starts in ${n} days`;
  }

  get completedCount(): number {
    return this.trips.filter(t => t.status === 'completed').length;
  }

  /** Distinct places across trips that weren't cancelled. */
  get destinationsCount(): number {
    return new Set(this.trips.filter(t => t.status !== 'cancelled').map(t => t.destination.trim().toLowerCase())).size;
  }

  get plannedDays(): number {
    return this.trips
      .filter(t => t.status !== 'cancelled')
      .reduce((sum, t) => sum + (t.itinerary?.length ?? 0), 0);
  }

  onProfileImageError(event: Event): void {
    this.imageService.onImageError(event, 'profile');
  }
}
