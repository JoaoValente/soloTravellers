import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { TripService, Destination } from '../../services/trip.service';
import { ImageService } from '../../services/image.service';
import { environment } from '../../../environments/environment';

@Component({
  selector: 'app-discover',
  imports: [CommonModule, FormsModule],
  templateUrl: './discover.component.html',
  styleUrl: './discover.component.css'
})
export class DiscoverComponent implements OnInit {
  destinations: Destination[] = [];
  filteredDestinations: Destination[] = [];
  loading = true;
  loadError = '';
  
  searchQuery = '';
  selectedCategory = '';
  selectedBudget = '';
  selectedRegion = '';

  constructor(
    private tripService: TripService,
    private imageService: ImageService
  ) {}

  ngOnInit(): void {
    this.loadDestinations();
  }

  loadDestinations(): void {
    this.loading = true;
    this.loadError = '';
    
    // Use real backend service
    this.tripService.getDestinations().subscribe({
      next: (destinations) => {
        this.destinations = destinations;
        this.filteredDestinations = [...this.destinations];
        this.loading = false;
      },
      error: (error) => {
        console.error('Error loading destinations:', error);
        if (environment.useMockData) {
          this.destinations = this.tripService.getMockDestinations();
        } else {
          this.destinations = [];
          this.loadError = 'Could not load destinations. Please try again in a moment.';
        }
        this.filteredDestinations = [...this.destinations];
        this.loading = false;
      }
    });
  }

  applyFilters(): void {
    if (this.searchQuery || this.selectedCategory || this.selectedBudget || this.selectedRegion) {
      // Use backend search when filters are applied
      const filters = {
        category: this.selectedCategory,
        budget: this.selectedBudget,
        region: this.selectedRegion
      };

      this.tripService.searchDestinations(this.searchQuery, filters).subscribe({
        next: (destinations) => {
          this.filteredDestinations = destinations;
        },
        error: (error) => {
          console.error('Error searching destinations:', error);
          // Fallback to local filtering
          this.localFilter();
        }
      });
    } else {
      // No filters applied, show all destinations
      this.filteredDestinations = [...this.destinations];
    }
  }

  private localFilter(): void {
    this.filteredDestinations = this.destinations.filter(destination => {
      const matchesSearch = !this.searchQuery || 
        destination.name.toLowerCase().includes(this.searchQuery.toLowerCase()) ||
        destination.country.toLowerCase().includes(this.searchQuery.toLowerCase());
      
      const matchesCategory = !this.selectedCategory || 
        destination.categories.some(cat => cat.toLowerCase().includes(this.selectedCategory.toLowerCase()));
      
      const matchesRegion = !this.selectedRegion || 
        destination.region === this.selectedRegion;

      return matchesSearch && matchesCategory && matchesRegion;
    });
  }

  getDestinationImage(destination: Destination): string {
    return destination.imageUrl || this.imageService.getDestinationImage(destination.name);
  }

  onImageError(event: any): void {
    this.imageService.onImageError(event, 'destination');
  }

  onSearch(): void {
    this.applyFilters();
  }

  onCategoryChange(): void {
    this.applyFilters();
  }

  onBudgetChange(): void {
    this.applyFilters();
  }

  onRegionChange(): void {
    this.applyFilters();
  }
}
