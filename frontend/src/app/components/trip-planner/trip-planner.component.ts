import { Component, OnDestroy, OnInit, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, Router } from '@angular/router';
import { Subscription, concat, from } from 'rxjs';
import { concatMap, map } from 'rxjs/operators';
import { AiService, TripPlanRequest, TripPlanResponse, Route, Accommodation, Restaurant, Activity } from '../../services/ai.service';
import { TripService } from '../../services/trip.service';
import { MapPoint, MapService } from '../../services/map.service';
import { MapComponent } from '../map/map.component';
import { tripDays } from '../../core/trip-display';

// Activity locations are geocoded one per second; cap how many are pinned.
const MAX_MAPPED_ACTIVITIES = 15;

@Component({
  selector: 'app-trip-planner',
  imports: [CommonModule, FormsModule, MapComponent],
  templateUrl: './trip-planner.component.html',
  styleUrl: './trip-planner.component.css'
})
export class TripPlannerComponent implements OnInit, OnDestroy {
  private aiService = inject(AiService);
  private tripService = inject(TripService);
  private mapService = inject(MapService);
  private route = inject(ActivatedRoute);
  private router = inject(Router);

  tripTitle = '';
  tripRequest: TripPlanRequest = {
    destination: '',
    duration: 3,
    budget: 'mid-range',
    budgetAmount: 1500,
    budgetCurrency: 'USD',
    interests: [],
    travelStyle: 'cultural',
    startDate: '',
    endDate: '',
    routes: [],
    accommodations: [],
    restaurants: [],
    activities: []
  };

  isGenerating = false;
  isSaving = false;
  error = '';
  tripPlan: TripPlanResponse | null = null;
  /** The request that produced tripPlan, so a later form edit doesn't change what gets saved. */
  private planRequest: TripPlanRequest | null = null;
  planningMode: 'automatic' | 'manual' = 'automatic';
  points: MapPoint[] = [];
  showRouteInfo = true;
  private mapSub?: Subscription;

  budgetPresets = [
    { value: 'budget', label: 'Budget ($0 - $500)', min: 0, max: 500 },
    { value: 'mid-range', label: 'Mid-range ($500 - $1500)', min: 500, max: 1500 },
    { value: 'luxury', label: 'Luxury ($1500+)', min: 1500, max: 5000 },
    { value: 'custom', label: 'Custom Amount', min: 0, max: 10000 }
  ];

  availableInterests = [
    'Museums', 'Food', 'Nightlife', 'Nature', 'Shopping',
    'Adventure', 'Architecture', 'History', 'Art', 'Photography',
    'Culture', 'Sports', 'Music', 'Beach', 'Mountains'
  ];

  travelStyles = [
    { value: 'cultural', label: 'Cultural' },
    { value: 'backpacker', label: 'Backpacker' },
    { value: 'adventure', label: 'Adventure' },
    { value: 'relaxed', label: 'Relaxed' },
    { value: 'foodie', label: 'Foodie' },
    { value: 'luxury', label: 'Luxury' }
  ];

  transportModes = ['flight', 'train', 'bus', 'car', 'walk'];
  accommodationTypes = ['hotel', 'hostel', 'apartment', 'bnb', 'resort'];
  cuisineTypes = ['Italian', 'French', 'Asian', 'Mexican', 'Mediterranean', 'American', 'Local'];
  activityCategories = ['Sightseeing', 'Adventure', 'Cultural', 'Entertainment', 'Relaxation', 'Shopping'];

  readonly today = new Date().toISOString().slice(0, 10);

  ngOnInit(): void {
    const destination = this.route.snapshot.queryParamMap.get('destination');
    if (destination) {
      this.tripRequest.destination = destination.slice(0, 100);
      this.showDestination();
    }
    if (this.route.snapshot.queryParamMap.get('mode') === 'manual') {
      this.planningMode = 'manual';
    }
  }

  ngOnDestroy(): void {
    this.mapSub?.unsubscribe();
  }

  setPlanningMode(mode: 'automatic' | 'manual'): void {
    this.planningMode = mode;
    this.error = '';
  }

  onBudgetChange(): void {
    if (this.tripRequest.budget !== 'custom') {
      const preset = this.budgetPresets.find(p => p.value === this.tripRequest.budget);
      if (preset) {
        this.tripRequest.budgetAmount = preset.max;
      }
    }
  }

  toggleInterest(interest: string): void {
    if (!interest) return;
    const index = this.tripRequest.interests.indexOf(interest);
    if (index > -1) {
      this.tripRequest.interests.splice(index, 1);
    } else {
      this.tripRequest.interests.push(interest);
    }
  }

  isInterestSelected(interest: string): boolean {
    return this.tripRequest.interests.includes(interest);
  }

  /** Days covered by the chosen dates, or null when the dates aren't both set. */
  get datesDuration(): number | null {
    const { startDate, endDate } = this.tripRequest;
    return startDate && endDate && endDate >= startDate ? tripDays({ startDate, endDate }) : null;
  }

  private validate(): boolean {
    this.error = '';
    if (!this.tripRequest.destination.trim()) {
      this.error = 'Please enter a destination.';
      return false;
    }
    const { startDate, endDate } = this.tripRequest;
    if (startDate && endDate && endDate < startDate) {
      this.error = 'The end date must be on or after the start date.';
      return false;
    }
    if (!startDate && endDate) {
      this.error = 'Please pick a start date too.';
      return false;
    }
    return true;
  }

  generateTrip(): void {
    if (!this.validate()) return;

    // The AI service prefers an explicit duration over the dates, so derive it from them.
    const duration = this.datesDuration ?? Math.min(Math.max(Number(this.tripRequest.duration) || 3, 1), 14);
    if (duration > 14) {
      this.error = 'The AI planner handles trips of up to 14 days. Pick shorter dates, or plan manually.';
      return;
    }
    const request: TripPlanRequest = { ...this.tripRequest, destination: this.tripRequest.destination.trim(), duration };

    this.isGenerating = true;
    this.tripPlan = null;
    this.aiService.generateTripPlan(request).subscribe({
      next: plan => {
        this.tripPlan = plan;
        this.planRequest = request;
        this.isGenerating = false;
        this.showRouteInfo = true;
        this.showPlanOnMap(plan);
      },
      error: error => {
        this.isGenerating = false;
        this.error = error?.error?.error ?? 'Could not generate a trip plan. Please try again.';
      }
    });
  }

  saveGeneratedTrip(): void {
    if (!this.tripPlan || !this.planRequest || this.isSaving) return;
    this.isSaving = true;
    this.error = '';
    this.tripService.saveGeneratedPlan(this.tripPlan, this.planRequest).subscribe({
      next: trip => this.router.navigate(['/trips', trip.id]),
      error: error => {
        this.isSaving = false;
        this.error = error?.error?.error ?? 'Could not save the trip. Please try again.';
      }
    });
  }

  getActivityIcon(category: string): string {
    const icons: Record<string, string> = {
      sightseeing: 'fas fa-binoculars',
      dining: 'fas fa-utensils',
      food: 'fas fa-utensils',
      culture: 'fas fa-landmark',
      shopping: 'fas fa-shopping-bag',
      adventure: 'fas fa-mountain',
      relaxation: 'fas fa-spa',
      transport: 'fas fa-bus'
    };
    return icons[(category || '').toLowerCase()] || 'fas fa-map-pin';
  }

  get planRequestCurrency(): string {
    return this.planRequest?.budgetCurrency || 'USD';
  }

  toggleRouteInfo(): void {
    this.showRouteInfo = !this.showRouteInfo;
  }

  getTotalCost(): number {
    return this.tripPlan?.itinerary.reduce((total, day) => total + day.estimatedCost, 0) || 0;
  }

  /** Pins the destination on the map once the user has typed it. */
  showDestination(): void {
    const destination = this.tripRequest.destination.trim();
    if (!destination || this.tripPlan) return;
    this.mapSub?.unsubscribe();
    this.mapSub = this.mapService.geocode(destination).subscribe(geo => {
      this.points = geo ? [{ lat: geo.latitude, lng: geo.longitude, title: destination, kind: 'upcoming' }] : [];
    });
  }

  /** Pins the destination, then each planned activity as it is geocoded. */
  private showPlanOnMap(plan: TripPlanResponse): void {
    this.mapSub?.unsubscribe();
    this.points = [];
    const activities = plan.itinerary
      .flatMap(day => day.activities.map(activity => ({ day: day.day, activity })))
      .filter(({ activity }) => activity.location && activity.location !== plan.destination)
      .slice(0, MAX_MAPPED_ACTIVITIES);

    const destination$ = this.mapService.geocode(plan.destination).pipe(
      map(geo => geo ? [{ lat: geo.latitude, lng: geo.longitude, title: plan.destination, kind: 'upcoming' as const }] : [])
    );
    const activities$ = from(activities).pipe(
      concatMap(({ day, activity }) => this.mapService.geocode(`${activity.location}, ${plan.destination}`).pipe(
        map(geo => geo ? [{
          lat: geo.latitude, lng: geo.longitude, title: activity.name,
          subtitle: `Day ${day} · ${activity.startTime} · ${activity.location}`, kind: 'place' as const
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
      this.points = activityPoints.length > 0 ? [...activityPoints] : destinationPoint;
    });
  }

  // Route management methods
  addRoute(): void {
    const newRoute: Route = {
      from: '',
      to: '',
      transportMode: 'flight',
      departureTime: '',
      arrivalTime: '',
      cost: 0,
      duration: 0
    };
    this.tripRequest.routes = this.tripRequest.routes || [];
    this.tripRequest.routes.push(newRoute);
  }

  removeRoute(index: number): void {
    this.tripRequest.routes?.splice(index, 1);
  }

  // Accommodation management methods
  addAccommodation(): void {
    const newAccommodation: Accommodation = {
      name: '',
      type: 'hotel',
      checkIn: '',
      checkOut: '',
      location: '',
      cost: 0,
      rating: 0,
      amenities: []
    };
    this.tripRequest.accommodations = this.tripRequest.accommodations || [];
    this.tripRequest.accommodations.push(newAccommodation);
  }

  removeAccommodation(index: number): void {
    this.tripRequest.accommodations?.splice(index, 1);
  }

  // Restaurant management methods
  addRestaurant(): void {
    const newRestaurant: Restaurant = {
      name: '',
      cuisine: '',
      location: '',
      date: '',
      time: '',
      cost: 0,
      rating: 0,
      dietaryRestrictions: []
    };
    this.tripRequest.restaurants = this.tripRequest.restaurants || [];
    this.tripRequest.restaurants.push(newRestaurant);
  }

  removeRestaurant(index: number): void {
    this.tripRequest.restaurants?.splice(index, 1);
  }

  // Activity management methods
  addActivity(): void {
    const newActivity: Activity = {
      name: '',
      category: '',
      location: '',
      date: '',
      startTime: '',
      endTime: '',
      cost: 0,
      rating: 0,
      duration: 0
    };
    this.tripRequest.activities = this.tripRequest.activities || [];
    this.tripRequest.activities.push(newActivity);
  }

  removeActivity(index: number): void {
    this.tripRequest.activities?.splice(index, 1);
  }

  saveManualTrip(): void {
    if (!this.validate() || this.isSaving) return;
    if (!this.tripRequest.startDate) {
      this.error = 'Please pick the trip dates.';
      return;
    }

    this.isSaving = true;
    this.tripService.createTripFromPlan({
      ...this.tripRequest,
      destination: this.tripRequest.destination.trim(),
      title: this.tripTitle
    }).subscribe({
      next: trip => this.router.navigate(['/trips', trip.id]),
      error: error => {
        this.isSaving = false;
        this.error = error?.error?.error ?? 'Could not save the trip. Please try again.';
      }
    });
  }
}
