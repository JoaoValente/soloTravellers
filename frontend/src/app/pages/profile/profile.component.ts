import { Component, OnInit, inject } from '@angular/core';
import { DatePipe } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { HttpErrorResponse } from '@angular/common/http';
import { UserService, User } from '../../services/user.service';
import { ImageService } from '../../services/image.service';
import { Trip, TripService } from '../../services/trip.service';
import { MapPoint, MapService } from '../../services/map.service';
import { MapComponent } from '../../components/map/map.component';
import { TripCardComponent } from '../../components/trip-card/trip-card.component';
import { sortTrips } from '../../core/trip-display';
import { tripPoints } from '../../core/trip-points';

interface ProfileForm {
  firstName: string;
  lastName: string;
  location: string;
  bio: string;
  profilePicture: string;
  travelStyle: string[];
  budgetRange: string;
  interests: string[];
}

@Component({
  selector: 'app-profile',
  imports: [FormsModule, DatePipe, RouterLink, MapComponent, TripCardComponent],
  templateUrl: './profile.component.html',
  styleUrl: './profile.component.css'
})
export class ProfileComponent implements OnInit {
  private userService = inject(UserService);
  private imageService = inject(ImageService);
  private tripService = inject(TripService);
  private mapService = inject(MapService);

  user: User | null = this.userService.getCurrentUser();
  trips: Trip[] = [];
  points: MapPoint[] = [];
  loading = true;
  loadError = '';

  editing = false;
  saving = false;
  formError = '';
  saved = false;
  form: ProfileForm = this.toForm(null);

  showPassword = false;
  currentPassword = '';
  newPassword = '';
  passwordMessage = '';
  passwordError = '';

  readonly travelStyles = ['Backpacker', 'Cultural', 'Adventure', 'Foodie', 'Relaxed', 'Luxury', 'Slow travel', 'Digital nomad'];
  readonly budgetRanges = ['Under $50 per day', '$50 - $150 per day', '$150 - $300 per day', '$300+ per day'];
  readonly interestOptions = ['Museums', 'Food', 'Nightlife', 'Nature', 'Hiking', 'Beaches', 'Architecture', 'History',
    'Art', 'Photography', 'Music', 'Shopping', 'Local markets', 'Wellness'];

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.loading = true;
    this.loadError = '';
    this.userService.getProfile().subscribe({
      next: user => {
        this.user = user;
        this.loading = false;
      },
      error: () => {
        this.loadError = 'Could not load your profile. Please try again.';
        this.loading = false;
      }
    });
    this.tripService.getTrips().subscribe({
      next: trips => {
        this.trips = sortTrips(trips);
        tripPoints(this.trips.filter(t => t.status !== 'cancelled'), this.mapService).subscribe(points => this.points = points);
      },
      error: () => this.trips = []
    });
  }

  get fullName(): string {
    return [this.user?.firstName, this.user?.lastName].filter(Boolean).join(' ');
  }

  get profileImage(): string {
    return this.user?.profilePicture || this.imageService.getProfileImage();
  }

  get tripCount(): number {
    return this.trips.filter(t => t.status !== 'cancelled').length;
  }

  get completedCount(): number {
    return this.trips.filter(t => t.status === 'completed').length;
  }

  get destinationsCount(): number {
    return new Set(this.trips.filter(t => t.status !== 'cancelled').map(t => t.destination.trim().toLowerCase())).size;
  }

  onImageError(event: Event): void {
    this.imageService.onImageError(event, 'profile');
  }

  // ---- Editing ----------------------------------------------------------------

  startEdit(): void {
    this.form = this.toForm(this.user);
    this.formError = '';
    this.saved = false;
    this.editing = true;
  }

  toggle(list: string[], value: string): void {
    const i = list.indexOf(value);
    if (i >= 0) list.splice(i, 1); else list.push(value);
  }

  save(): void {
    const f = this.form;
    if (!f.firstName.trim() || !f.lastName.trim()) {
      this.formError = 'First and last name are required.';
      return;
    }
    const picture = f.profilePicture.trim();
    if (picture && !/^https:\/\//i.test(picture)) {
      this.formError = 'The photo must be an https:// image link.';
      return;
    }
    this.saving = true;
    this.formError = '';
    this.userService.updateProfile({
      firstName: f.firstName.trim(),
      lastName: f.lastName.trim(),
      location: f.location.trim(),
      bio: f.bio.trim(),
      profilePicture: picture,
      preferences: { travelStyle: f.travelStyle, budgetRange: f.budgetRange, interests: f.interests }
    }).subscribe({
      next: user => {
        this.user = user;
        this.saving = false;
        this.editing = false;
        this.saved = true;
      },
      error: (error: HttpErrorResponse) => {
        this.saving = false;
        this.formError = error?.error?.error ?? 'Could not save your profile. Please try again.';
      }
    });
  }

  changePassword(): void {
    this.passwordMessage = '';
    this.passwordError = '';
    if (this.newPassword.length < 8) {
      this.passwordError = 'The new password must be at least 8 characters.';
      return;
    }
    this.userService.changePassword(this.currentPassword, this.newPassword).subscribe({
      next: () => {
        this.passwordMessage = 'Password updated.';
        this.currentPassword = '';
        this.newPassword = '';
        this.showPassword = false;
      },
      error: (error: HttpErrorResponse) => {
        this.passwordError = error?.error?.error ?? 'Could not change the password.';
      }
    });
  }

  private toForm(user: User | null): ProfileForm {
    return {
      firstName: user?.firstName ?? '',
      lastName: user?.lastName ?? '',
      location: user?.location ?? '',
      bio: user?.bio ?? '',
      profilePicture: user?.profilePicture ?? '',
      travelStyle: [...(user?.preferences?.travelStyle ?? [])],
      budgetRange: user?.preferences?.budgetRange ?? '',
      interests: [...(user?.preferences?.interests ?? [])]
    };
  }
}
