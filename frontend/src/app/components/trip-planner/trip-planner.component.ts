import { Component } from '@angular/core';

@Component({
  selector: 'app-trip-planner',
  imports: [],
  templateUrl: './trip-planner.component.html',
  styleUrl: './trip-planner.component.css'
})
export class TripPlannerComponent {

  generateItinerary() {
    // This would connect to your backend API to generate AI-powered itinerary
    console.log('Generating itinerary with AI...');
  }

  initializeMap() {
    // This would initialize Google Maps
    console.log('Initializing Google Maps...');
  }
}
