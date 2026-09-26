import { Component, OnInit } from '@angular/core';
import { RouterLink } from '@angular/router';
import { CommonModule } from '@angular/common';
import { UserService, User } from '../../services/user.service';
import { ImageService } from '../../services/image.service';
import { environment } from '../../../environments/environment';

@Component({
  selector: 'app-dashboard',
  imports: [RouterLink, CommonModule],
  templateUrl: './dashboard.component.html',
  styleUrl: './dashboard.component.css'
})
export class DashboardComponent implements OnInit {
  user: User | null = null;
  profileImageUrl: string = '';
  isLoading: boolean = true;
  
  // Mock data for dashboard cards
  upcomingTrips = [
    {
      destination: 'Tokyo, Japan',
      dates: 'Dec 15-22, 2024',
      image: '',
      participants: 3,
      status: 'active',
      progress: 75
    },
    {
      destination: 'Barcelona, Spain', 
      dates: 'Jan 8-15, 2025',
      image: '',
      participants: 2,
      status: 'planning',
      progress: 30
    },
    {
      destination: 'Paris, France',
      dates: 'Feb 20-27, 2025',
      image: '',
      participants: 1,
      status: 'planning',
      progress: 15
    },
    {
      destination: 'London, UK',
      dates: 'Mar 10-17, 2025',
      image: '',
      participants: 4,
      status: 'draft',
      progress: 5
    }
  ];

  travelBuddies = [
    { name: 'Emily Chen', image: '', location: 'Vancouver, Canada' },
    { name: 'Marcus Rodriguez', image: '', location: 'Mexico City, Mexico' },
    { name: 'Aria Patel', image: '', location: 'Mumbai, India' }
  ];

  constructor(
    private userService: UserService,
    public imageService: ImageService
  ) {}

  ngOnInit() {
    this.loadUserData();
    this.initializeImages();
  }

  initializeImages() {
    // Initialize trip images
    this.upcomingTrips.forEach(trip => {
      trip.image = this.imageService.getDestinationImage(trip.destination);
      console.log(`Loading image for ${trip.destination}: ${trip.image}`); // Debug log
    });

    // Initialize buddy profile images
    this.travelBuddies.forEach(buddy => {
      buddy.image = this.imageService.getProfileImage();
    });
  }

  onTripImageError(event: any, trip: any) {
    console.log(`Image error for ${trip.destination}, using fallback`);
    // First try to get a backup destination image
    event.target.src = this.imageService.getBackupDestinationImage();
    
    // If that also fails, use the service's error handler
    event.target.onerror = () => {
      this.imageService.onImageError(event, 'destination');
    };
  }

  loadUserData() {
    // Try to get user from service first
    this.user = this.userService.getCurrentUser();
    
    if (this.user) {
      this.profileImageUrl = this.user.profilePicture || this.imageService.getProfileImage();
      this.isLoading = false;
    } else {
      // Load profile from backend
      this.userService.getProfile().subscribe({
        next: (userData: User) => {
          this.user = userData;
          this.userService.setCurrentUser(userData);
          this.profileImageUrl = userData.profilePicture || this.imageService.getProfileImage();
          this.isLoading = false;
        },
        error: (error: any) => {
          console.error('Error loading user data:', error);
          this.user = environment.useMockData ? this.userService.getMockUser() : null;
          this.profileImageUrl = this.imageService.getProfileImage();
          this.isLoading = false;
        }
      });
    }
  }

  onImageError() {
    this.profileImageUrl = this.imageService.getProfileImage();
  }

  get userName(): string {
    return this.user?.firstName || 'User';
  }

  get visitedCities(): number {
    return this.user?.stats?.countriesVisited ?? 0;
  }

  get activeTrips(): number {
    return this.user?.stats?.tripsCount ?? 0;
  }

  get travelMatches(): number {
    return this.user?.stats?.connectionsCount ?? 0;
  }
}
