import { Component, Input, inject } from '@angular/core';
import { CurrencyPipe, DatePipe } from '@angular/common';
import { RouterLink } from '@angular/router';
import { Trip } from '../../services/trip.service';
import { ImageService } from '../../services/image.service';
import { STATUS_BADGE, STATUS_LABEL, tripDays } from '../../core/trip-display';

/** Clickable summary card for a trip; opens the trip's detail page. */
@Component({
  selector: 'app-trip-card',
  imports: [RouterLink, DatePipe, CurrencyPipe],
  template: `
    <a class="trip-card card border-0 shadow-sm h-100 text-decoration-none" [routerLink]="['/trips', trip.id]">
      <div class="position-relative">
        <img [src]="image" (error)="imageService.onImageError($event, 'destination')" class="card-img-top"
             [alt]="trip.destination" loading="lazy">
        <span [class]="'badge position-absolute top-0 end-0 m-2 ' + badge">
          {{ label }}
        </span>
        @if (trip.type === 'ai_generated') {
          <span class="badge bg-dark bg-opacity-75 position-absolute top-0 start-0 m-2">
            <i class="fas fa-magic me-1"></i>AI plan
          </span>
        }
      </div>
      <div class="card-body">
        <h6 class="fw-bold text-dark mb-1 text-truncate" [title]="trip.title">{{ trip.title }}</h6>
        <p class="text-secondary small mb-2 text-truncate">
          <i class="fas fa-map-marker-alt me-1"></i>{{ trip.destination }}
        </p>
        <p class="text-secondary small mb-0">
          <i class="far fa-calendar me-1"></i>{{ trip.startDate | date:'MMM d' }} – {{ trip.endDate | date:'MMM d, y' }}
          <span class="ms-1">· {{ days }} {{ days === 1 ? 'day' : 'days' }}</span>
        </p>
      </div>
      <div class="card-footer bg-white border-0 pt-0 d-flex justify-content-between small text-secondary">
        <span><i class="fas fa-list-ul me-1"></i>{{ trip.activities?.length || 0 }} activities</span>
        @if (trip.budget) {
          <span>{{ trip.budget | currency:(trip.currency || 'USD'):'symbol':'1.0-0' }}</span>
        }
      </div>
    </a>
  `,
  styles: [`
    .trip-card { transition: transform .2s ease, box-shadow .2s ease; overflow: hidden; }
    .trip-card:hover { transform: translateY(-3px); box-shadow: 0 10px 25px rgba(0,0,0,.15) !important; }
    .card-img-top { height: 150px; object-fit: cover; }
  `]
})
export class TripCardComponent {
  @Input({ required: true }) trip!: Trip;
  readonly imageService = inject(ImageService);

  get image(): string {
    return this.trip.imageUrl || this.imageService.getDestinationImage(this.trip.destination);
  }

  get badge(): string {
    return STATUS_BADGE[this.trip.status];
  }

  get label(): string {
    return STATUS_LABEL[this.trip.status];
  }

  get days(): number {
    return tripDays(this.trip);
  }
}
