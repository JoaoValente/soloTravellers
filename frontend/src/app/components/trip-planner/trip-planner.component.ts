import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AiService, TripPlanRequest, TripPlanResponse, DayPlan, Route, Accommodation, Restaurant, Activity } from '../../services/ai.service';
import { TripService } from '../../services/trip.service';
import { ImageService } from '../../services/image.service';
import { MapComponent } from '../map/map.component';

@Component({
  selector: 'app-trip-planner',
  imports: [CommonModule, FormsModule, MapComponent],
  templateUrl: './trip-planner.component.html',
  styleUrl: './trip-planner.component.css'
})
export class TripPlannerComponent implements OnInit {
  tripRequest: TripPlanRequest = {
    destination: '',
    duration: 3,
    budget: 'mid-range',
    budgetAmount: 1000,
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
  tripPlan: TripPlanResponse | null = null;
  planningMode: 'automatic' | 'manual' = 'automatic';
  
  // Budget options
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

  transportModes = ['flight', 'train', 'bus', 'car', 'walk'];
  accommodationTypes = ['hotel', 'hostel', 'apartment', 'bnb', 'resort'];
  cuisineTypes = ['Italian', 'French', 'Asian', 'Mexican', 'Mediterranean', 'American', 'Local'];
  activityCategories = ['Sightseeing', 'Adventure', 'Cultural', 'Entertainment', 'Relaxation', 'Shopping'];

  // Map-related properties
  currentTripId?: string;
  mapCenter: { lat: number; lng: number } = { lat: 48.8566, lng: 2.3522 }; // Default to Paris
  showRouteInfo = false;
  
  constructor(
    private aiService: AiService,
    private tripService: TripService,
    private imageService: ImageService
  ) {}

  ngOnInit(): void {
    this.initializeMap();
  }

  setPlanningMode(mode: 'automatic' | 'manual'): void {
    this.planningMode = mode;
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

  generateTrip(): void {
    if (!this.tripRequest.destination.trim()) {
      alert('Please enter a destination');
      return;
    }

    this.isGenerating = true;

    // Use real backend service
    this.aiService.generateTripPlan(this.tripRequest).subscribe({
      next: (response) => {
        this.tripPlan = response;
        this.isGenerating = false;
        this.currentTripId = 'generated_trip_' + Date.now();
        this.showRouteInfo = true; // Show route info when trip is generated
        this.loadTripRoutes(); // Load routes when trip is generated
      },
      error: (error) => {
        console.error('Error generating trip plan:', error);
        // Fallback to mock data on error
        this.tripPlan = this.aiService.getMockTripPlan(this.tripRequest.destination, this.tripRequest.duration);
        this.isGenerating = false;
        this.currentTripId = 'mock_trip_' + Date.now();
        this.showRouteInfo = true; // Show route info for fallback data too
        this.loadTripRoutes(); // Also load routes for fallback data
        alert('Failed to connect to AI service. Showing sample data.');
      }
    });
  }

  initializeMap(): void {
    // This would initialize Google Maps
    console.log('Initializing Google Maps...');
    // Simulate map initialization - routes are now shown via CSS animations
    this.loadTripRoutes();
  }

  loadTripRoutes(): void {
    // This would load the trip routes on the map
    console.log('Loading trip routes on map...');
    if (this.tripPlan) {
      console.log('Trip plan routes:', this.tripPlan);
      // Here you would integrate with Google Maps API to show routes
      // For now, the routes are shown via CSS animations in the template
    }
  }

  getActivityIcon(category: string): string {
    const icons: { [key: string]: string } = {
      'Sightseeing': 'fas fa-eye',
      'Food': 'fas fa-utensils',
      'Culture': 'fas fa-university',
      'Shopping': 'fas fa-shopping-bag',
      'Adventure': 'fas fa-mountain',
      'default': 'fas fa-map-pin'
    };
    return icons[category] || icons['default'];
  }

  getTotalCost(): number {
    return this.tripPlan?.itinerary.reduce((total, day) => total + day.estimatedCost, 0) || 0;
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
    if (!this.tripRequest.destination.trim()) {
      alert('Please enter a destination');
      return;
    }

    // Save manual trip using trip service
    this.tripService.createTripFromPlan(this.tripRequest).subscribe({
      next: (response) => {
        console.log('Manual trip saved:', response);
        alert(`Trip "${response.title || response.destination}" saved successfully!`);
        
        // Create a mock trip plan for display and map loading
        this.tripPlan = this.aiService.getMockTripPlan(this.tripRequest.destination, this.tripRequest.duration);
        this.loadTripRoutes(); // Load routes when manual trip is saved
        
        // Reset form or navigate to trip view
        // this.router.navigate(['/trips', response.id]);
      },
      error: (error) => {
        console.error('Error saving trip:', error);
        alert('Error saving trip. Please try again.');
      }
    });
  }

  toggleRouteInfo(): void {
    this.showRouteInfo = !this.showRouteInfo;
  }

  updateMapCenter(): void {
    // Update map center based on destination
    if (this.tripRequest.destination) {
      // This would geocode the destination and update mapCenter
      // For now, using default coordinates
      console.log('Updating map center for:', this.tripRequest.destination);
    }
  }
}
