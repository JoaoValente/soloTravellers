import { Component } from '@angular/core';
import { TripPlannerComponent } from '../../components/trip-planner/trip-planner.component';

@Component({
  selector: 'app-trips',
  imports: [TripPlannerComponent],
  templateUrl: './trips.component.html',
  styleUrl: './trips.component.css'
})
export class TripsComponent {

}
