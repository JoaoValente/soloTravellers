import { Component, OnDestroy, OnInit, inject } from '@angular/core';
import { CurrencyPipe, DatePipe } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { HttpErrorResponse } from '@angular/common/http';
import { Observable, Subscription, concat, forkJoin, from, of } from 'rxjs';
import { catchError, concatMap, map } from 'rxjs/operators';
import { Activity, NewItineraryItem, Trip, TripService, TripUpdate } from '../../services/trip.service';
import { BookingService, Reservation } from '../../services/booking.service';
import { MapPoint, MapService } from '../../services/map.service';
import { ImageService } from '../../services/image.service';
import { MapComponent } from '../../components/map/map.component';
import { ChatPanelService } from '../../core/chat-panel.service';
import { STATUS_BADGE, STATUS_LABEL, daysUntil, tripDays } from '../../core/trip-display';

// Each activity location is a separate geocoding call (rate limited to ~1/s), so cap them.
const MAX_MAPPED_ACTIVITIES = 20;

const CATEGORY_ICONS: Record<string, string> = {
  sightseeing: 'fa-binoculars',
  dining: 'fa-utensils',
  food: 'fa-utensils',
  restaurant: 'fa-utensils',
  culture: 'fa-landmark',
  cultural: 'fa-landmark',
  adventure: 'fa-hiking',
  relaxation: 'fa-spa',
  transport: 'fa-bus',
  shopping: 'fa-shopping-bag',
  entertainment: 'fa-ticket-alt',
  nightlife: 'fa-glass-cheers',
  hotel: 'fa-bed'
};

interface ActivityForm {
  day: number;
  time: string;
  title: string;
  location: string;
  category: string;
  cost: number | null;
  duration: number | null;
  description: string;
}

interface ReservationForm {
  type: 'hotel' | 'restaurant';
  name: string;
  address: string;
  checkIn: string;
  checkOut: string;
  rooms: number;
  date: string;
  time: string;
  guests: number;
  totalCost: number | null;
  confirmationNumber: string;
  specialRequests: string;
}

@Component({
  selector: 'app-trip-detail',
  imports: [FormsModule, RouterLink, DatePipe, CurrencyPipe, MapComponent],
  templateUrl: './trip-detail.component.html',
  styleUrl: './trip-detail.component.css'
})
export class TripDetailComponent implements OnInit, OnDestroy {
  private route = inject(ActivatedRoute);
  private router = inject(Router);
  private tripService = inject(TripService);
  private bookingService = inject(BookingService);
  private mapService = inject(MapService);
  readonly imageService = inject(ImageService);
  readonly chat = inject(ChatPanelService);

  trip: Trip | null = null;
  reservations: Reservation[] = [];
  reservationsError = false;
  points: MapPoint[] = [];
  loading = true;
  loadError = '';
  actionError = '';
  busy = false;

  editing = false;
  edit: Required<Omit<TripUpdate, 'status'>> = this.blankEdit();

  showActivityForm = false;
  activityForm: ActivityForm = this.blankActivity(1);

  showReservationForm = false;
  reservationForm: ReservationForm = this.blankReservation();

  readonly categories = ['Sightseeing', 'Dining', 'Culture', 'Adventure', 'Relaxation', 'Transport', 'Shopping', 'Nightlife'];
  readonly currencies = ['USD', 'EUR', 'GBP', 'JPY', 'AUD', 'CAD', 'BRL'];

  private mapSub?: Subscription;

  ngOnInit(): void {
    const id = this.route.snapshot.paramMap.get('id') ?? '';
    this.load(id);
  }

  ngOnDestroy(): void {
    this.mapSub?.unsubscribe();
  }

  load(id: string): void {
    this.loading = true;
    this.loadError = '';
    this.reservationsError = false;
    forkJoin({
      trip: this.tripService.getTrip(id),
      // Reservations are secondary: show the trip even if the booking service is down.
      reservations: this.bookingService.getTripReservations(id).pipe(
        catchError(() => {
          this.reservationsError = true;
          return of([] as Reservation[]);
        })
      )
    }).subscribe({
      next: ({ trip, reservations }) => {
        this.setTrip(trip);
        this.reservations = reservations;
        this.loading = false;
      },
      error: (error: HttpErrorResponse) => {
        this.loading = false;
        this.loadError = error.status === 404 || error.status === 400 ? 'This trip does not exist.'
          : error.status === 403 ? 'This trip belongs to someone else.'
          : 'Could not load this trip. Please try again.';
      }
    });
  }

  private setTrip(trip: Trip, refreshMap = true): void {
    const destinationChanged = this.trip?.destination !== trip.destination;
    this.trip = trip;
    if (refreshMap || destinationChanged) {
      this.loadMap(trip);
    }
  }

  /** Pins the destination first, then each activity location as it is geocoded. */
  private loadMap(trip: Trip): void {
    this.mapSub?.unsubscribe();
    this.points = [];

    const activities = (trip.itinerary ?? [])
      .flatMap(day => day.activities.map(activity => ({ day: day.day, activity })))
      .filter(({ activity }) => activity.location && activity.location !== trip.destination)
      .slice(0, MAX_MAPPED_ACTIVITIES);

    const destination$ = this.mapService.geocode(trip.destination).pipe(
      map(geo => geo ? [{ lat: geo.latitude, lng: geo.longitude, title: trip.destination, subtitle: 'Destination', kind: 'upcoming' as const }] : [])
    );
    const activities$ = from(activities).pipe(
      concatMap(({ day, activity }) => this.mapService.geocode(`${activity.location}, ${trip.destination}`).pipe(
        map(geo => geo ? [{
          lat: geo.latitude, lng: geo.longitude, title: activity.name,
          subtitle: `Day ${day}${activity.time ? ' · ' + activity.time : ''} · ${activity.location}`, kind: 'place' as const
        }] : [])
      ))
    );

    let destinationPoint: MapPoint[] = [];
    const activityPoints: MapPoint[] = [];
    let first = true;
    this.mapSub = concat(destination$, activities$).subscribe(found => {
      if (first) {
        destinationPoint = found;
        first = false;
      } else {
        activityPoints.push(...found);
      }
      // Once activities are placed, the route between them says more than the city pin.
      this.points = activityPoints.length > 0 ? [...activityPoints] : destinationPoint;
    });
  }

  // ---- Derived values -------------------------------------------------------

  get statusLabel(): string {
    return this.trip ? STATUS_LABEL[this.trip.status] : '';
  }

  get statusBadge(): string {
    return this.trip ? STATUS_BADGE[this.trip.status] : '';
  }

  get days(): number {
    return this.trip ? tripDays(this.trip) : 0;
  }

  get dayNumbers(): number[] {
    return Array.from({ length: Math.max(this.days, 1) }, (_, i) => i + 1);
  }

  get countdown(): string {
    if (!this.trip || this.trip.status !== 'upcoming') return '';
    const n = daysUntil(this.trip.startDate);
    return n === 1 ? 'Starts tomorrow' : `Starts in ${n} days`;
  }

  get itineraryCost(): number {
    return (this.trip?.activities ?? []).reduce((sum, a) => sum + (a.cost || 0), 0);
  }

  get reservationsCost(): number {
    return this.reservations
      .filter(r => r.status !== 'cancelled' && r.currency === (this.trip?.currency || 'USD'))
      .reduce((sum, r) => sum + (r.totalCost || 0), 0);
  }

  get plannedSpend(): number {
    return this.itineraryCost + this.reservationsCost;
  }

  get budgetPercent(): number {
    const budget = this.trip?.budget || 0;
    return budget > 0 ? Math.min(100, Math.round((this.plannedSpend / budget) * 100)) : 0;
  }

  get canReopen(): boolean {
    return this.trip?.storedStatus === 'cancelled' || this.trip?.storedStatus === 'completed';
  }

  get recommendations(): any[] {
    const recs = this.trip?.metadata?.['recommendations'];
    return Array.isArray(recs) ? recs : [];
  }

  /** Non-empty entries from the manual planner's extra sections. */
  plannerExtras(key: 'routes' | 'accommodations' | 'restaurants' | 'activities'): any[] {
    const items = this.trip?.metadata?.[key];
    return Array.isArray(items) ? items.filter(item => item && (item.name || item.from || item.to)) : [];
  }

  get hasPlannerExtras(): boolean {
    return (['routes', 'accommodations', 'restaurants', 'activities'] as const).some(k => this.plannerExtras(k).length > 0);
  }

  categoryIcon(category: string): string {
    return CATEGORY_ICONS[(category || '').toLowerCase()] ?? 'fa-map-pin';
  }

  // ---- Trip actions ---------------------------------------------------------

  startEdit(): void {
    if (!this.trip) return;
    this.edit = {
      title: this.trip.title,
      description: this.trip.description ?? '',
      destination: this.trip.destination,
      startDate: this.trip.startDate,
      endDate: this.trip.endDate,
      budget: this.trip.budget ?? 0,
      currency: this.trip.currency ?? 'USD'
    };
    this.actionError = '';
    this.editing = true;
  }

  saveEdit(): void {
    if (!this.trip) return;
    const e = this.edit;
    if (!e.title.trim() || !e.destination.trim()) {
      this.actionError = 'Title and destination are required.';
      return;
    }
    if (!e.startDate || !e.endDate || e.endDate < e.startDate) {
      this.actionError = 'The end date must be on or after the start date.';
      return;
    }
    this.run(this.tripService.updateTrip(this.trip.id, {
      ...e,
      title: e.title.trim(),
      destination: e.destination.trim(),
      budget: Math.max(0, Number(e.budget) || 0)
    }), trip => {
      this.setTrip(trip, false);
      this.editing = false;
    });
  }

  setStatus(status: NonNullable<TripUpdate['status']>): void {
    if (!this.trip) return;
    if (status === 'cancelled' && !confirm('Cancel this trip? You can reopen it later.')) return;
    this.run(this.tripService.updateTrip(this.trip.id, { status }), trip => this.setTrip(trip, false));
  }

  deleteTrip(): void {
    if (!this.trip) return;
    if (!confirm(`Delete "${this.trip.title}"? This cannot be undone.`)) return;
    this.run(this.tripService.deleteTrip(this.trip.id), () => this.router.navigate(['/trips']));
  }

  // ---- Itinerary ------------------------------------------------------------

  openActivityForm(day = 1): void {
    this.activityForm = this.blankActivity(day);
    this.showActivityForm = true;
    this.actionError = '';
  }

  addActivity(): void {
    if (!this.trip) return;
    const f = this.activityForm;
    if (!f.title.trim()) {
      this.actionError = 'Give the activity a name.';
      return;
    }
    const item: NewItineraryItem = {
      day: Number(f.day) || 1,
      time: f.time || '',
      title: f.title.trim(),
      description: f.description.trim(),
      location: { address: f.location.trim(), city: this.trip.destination },
      category: f.category || 'Sightseeing',
      cost: Math.max(0, Number(f.cost) || 0),
      duration: Math.max(0, Number(f.duration) || 0)
    };
    this.run(this.tripService.addItineraryItem(this.trip.id, item), trip => {
      this.setTrip(trip);
      this.showActivityForm = false;
    });
  }

  removeActivity(activity: Activity): void {
    if (!this.trip || !confirm(`Remove "${activity.name}" from the itinerary?`)) return;
    this.run(this.tripService.removeItineraryItem(this.trip.id, activity.id), trip => this.setTrip(trip));
  }

  // ---- Reservations ---------------------------------------------------------

  openReservationForm(type: 'hotel' | 'restaurant'): void {
    this.reservationForm = this.blankReservation(type);
    this.showReservationForm = true;
    this.actionError = '';
  }

  addReservation(): void {
    if (!this.trip) return;
    const f = this.reservationForm;
    if (!f.name.trim()) {
      this.actionError = 'Enter the name of the hotel or restaurant.';
      return;
    }
    const common = {
      tripId: this.trip.id,
      name: f.name.trim(),
      address: f.address.trim(),
      city: this.trip.destination,
      guests: Number(f.guests) || 1,
      totalCost: Math.max(0, Number(f.totalCost) || 0),
      currency: this.trip.currency || 'USD',
      confirmationNumber: f.confirmationNumber.trim(),
      specialRequests: f.specialRequests.trim()
    };

    if (f.type === 'hotel') {
      if (!f.checkIn || !f.checkOut || f.checkOut <= f.checkIn) {
        this.actionError = 'Check-out must be after check-in.';
        return;
      }
      this.run(this.bookingService.addHotel({ ...common, checkIn: f.checkIn, checkOut: f.checkOut, rooms: Number(f.rooms) || 1 }),
        reservation => this.reservationAdded(reservation));
    } else {
      if (!f.date || !f.time) {
        this.actionError = 'Enter the date and time of the reservation.';
        return;
      }
      this.run(this.bookingService.addRestaurant({ ...common, date: f.date, time: f.time }),
        reservation => this.reservationAdded(reservation));
    }
  }

  private reservationAdded(reservation: Reservation): void {
    this.reservations = [reservation, ...this.reservations];
    this.showReservationForm = false;
  }

  confirmReservation(reservation: Reservation): void {
    this.run(this.bookingService.confirm(reservation.id), updated => this.replaceReservation(updated));
  }

  cancelReservation(reservation: Reservation): void {
    if (!confirm(`Mark the reservation at ${reservation.name} as cancelled?`)) return;
    this.run(this.bookingService.cancel(reservation.id), updated => this.replaceReservation(updated));
  }

  private replaceReservation(updated: Reservation): void {
    this.reservations = this.reservations.map(r => r.id === updated.id ? updated : r);
  }

  // ---- Helpers --------------------------------------------------------------

  /** Runs a write, showing the server's error message if it fails. */
  private run<T>(request: Observable<T>, onSuccess: (value: T) => void): void {
    this.busy = true;
    this.actionError = '';
    request.subscribe({
      next: value => {
        this.busy = false;
        onSuccess(value);
      },
      error: (error: HttpErrorResponse) => {
        this.busy = false;
        this.actionError = error?.error?.error ?? 'Something went wrong. Please try again.';
      }
    });
  }

  private blankEdit(): Required<Omit<TripUpdate, 'status'>> {
    return { title: '', description: '', destination: '', startDate: '', endDate: '', budget: 0, currency: 'USD' };
  }

  private blankActivity(day: number): ActivityForm {
    return { day, time: '', title: '', location: '', category: 'Sightseeing', cost: null, duration: null, description: '' };
  }

  private blankReservation(type: 'hotel' | 'restaurant' = 'hotel'): ReservationForm {
    const start = this.trip?.startDate ?? '';
    const end = this.trip?.endDate ?? '';
    return {
      type, name: '', address: '',
      checkIn: start, checkOut: end && end > start ? end : '', rooms: 1,
      date: start, time: '19:30', guests: 1,
      totalCost: null, confirmationNumber: '', specialRequests: ''
    };
  }
}
