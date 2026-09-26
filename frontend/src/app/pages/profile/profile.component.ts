import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { UserService, User } from '../../services/user.service';
import { ImageService } from '../../services/image.service';
import { TripService, Trip } from '../../services/trip.service';
import { MapComponent } from '../../components/map/map.component';
import { environment } from '../../../environments/environment';

@Component({
  selector: 'app-profile',
  imports: [CommonModule, MapComponent],
  templateUrl: './profile.component.html',
  styleUrl: './profile.component.css'
})
export class ProfileComponent implements OnInit {
  user: User | null = null;
  trips: Trip[] = [];
  loading = true;

  constructor(
    private userService: UserService,
    private imageService: ImageService,
    private tripService: TripService
  ) {}

  ngOnInit(): void {
    this.loadUserData();
    this.loadTrips();
  }

  loadUserData(): void {
    this.loading = true;
    
    // Try to get user from backend first
    if (this.userService.isLoggedIn()) {
      this.userService.getProfile().subscribe({
        next: (user) => {
          this.user = user;
          this.userService.setCurrentUser(user);
          this.loading = false;
        },
        error: (error) => {
          console.error('Error loading user profile:', error);
          this.user = environment.useMockData ? this.userService.getMockUser() : null;
          this.loading = false;
        }
      });
    } else {
      this.user = environment.useMockData ? this.userService.getMockUser() : null;
      this.loading = false;
    }
  }

  loadTrips(): void {
    // Try to get trips from backend
    this.tripService.getTrips().subscribe({
      next: (trips) => {
        this.trips = trips.slice(0, 3); // Show latest 3 trips
      },
      error: (error) => {
        console.error('Error loading trips:', error);
        this.trips = environment.useMockData ? this.tripService.getMockTrips().slice(0, 3) : [];
      }
    });
  }

  getProfileImage(): string {
    return this.user?.profilePicture || this.imageService.getProfileImage();
  }

  getCoverImage(): string {
    return this.imageService.getCoverImage();
  }

  getTripImage(trip: Trip): string {
    return trip.imageUrl || this.imageService.getDestinationImage(trip.destination);
  }

  onImageError(event: any, type: 'profile' | 'destination' | 'cover' = 'destination'): void {
    this.imageService.onImageError(event, type);
  }
}
