import { Injectable } from '@angular/core';

@Injectable({
  providedIn: 'root'
})
export class ImageService {
  private readonly fallbackImages = {
    profile: 'data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iMTIwIiBoZWlnaHQ9IjEyMCIgdmlld0JveD0iMCAwIDEyMCAxMjAiIGZpbGw9Im5vbmUiIHhtbG5zPSJodHRwOi8vd3d3LnczLm9yZy8yMDAwL3N2ZyI+CjxyZWN0IHdpZHRoPSIxMjAiIGhlaWdodD0iMTIwIiBmaWxsPSIjNjM2NkYxIi8+CjxjaXJjbGUgY3g9IjYwIiBjeT0iNDUiIHI9IjE4IiBmaWxsPSJ3aGl0ZSIvPgo8cGF0aCBkPSJNMzAgOTBDMzAgNzcuODQ2OSA0MC44NDY5IDY4IDU0IDY4SDY2QzgwLjE1MzEgNjggOTAgNzcuODQ2OSA5MCA5MFYxMDBIMzBWOTBaIiBmaWxsPSJ3aGl0ZSIvPgo8L3N2Zz4K',
    destination: 'https://images.unsplash.com/photo-1469474968028-56623f02e42e?w=800&h=600&fit=crop&auto=format', // Beautiful mountain landscape
    tokyo: 'https://images.unsplash.com/photo-1540959733332-eab4deabeeaf?w=800&h=600&fit=crop&auto=format',
    paris: 'https://images.unsplash.com/photo-1431274172761-fca41d930114?w=800&h=600&fit=crop&auto=format',
    barcelona: 'https://images.unsplash.com/photo-1523531294919-4bcd7c65e216?w=800&h=600&fit=crop&auto=format',
    london: 'https://images.unsplash.com/photo-1513635269975-59663e0ac1ad?w=800&h=600&fit=crop&auto=format',
    cover: 'https://images.unsplash.com/photo-1506905925346-21bda4d32df4?w=1200&h=400&fit=crop&auto=format' // Beautiful travel cover image
  };

  private readonly destinationImages: { [key: string]: string } = {
    // Tokyo, Japan
    'tokyo': 'https://images.unsplash.com/photo-1540959733332-eab4deabeeaf?w=800&h=600&fit=crop&auto=format',
    'tokyojapan': 'https://images.unsplash.com/photo-1540959733332-eab4deabeeaf?w=800&h=600&fit=crop&auto=format',
    'japan': 'https://images.unsplash.com/photo-1513407030348-c983a97b98d8?w=800&h=600&fit=crop&auto=format',
    
    // Paris, France
    'paris': 'https://images.unsplash.com/photo-1431274172761-fca41d930114?w=800&h=600&fit=crop&auto=format',
    'parisfrance': 'https://images.unsplash.com/photo-1431274172761-fca41d930114?w=800&h=600&fit=crop&auto=format',
    'france': 'https://images.unsplash.com/photo-1549144511-f099e773c147?w=800&h=600&fit=crop&auto=format',
    
    // Barcelona, Spain
    'barcelona': 'https://images.unsplash.com/photo-1523531294919-4bcd7c65e216?w=800&h=600&fit=crop&auto=format',
    'barcelonaspain': 'https://images.unsplash.com/photo-1523531294919-4bcd7c65e216?w=800&h=600&fit=crop&auto=format',
    'spain': 'https://images.unsplash.com/photo-1539037116277-4db20889f2d4?w=800&h=600&fit=crop&auto=format',
    
    // London, UK
    'london': 'https://images.unsplash.com/photo-1513635269975-59663e0ac1ad?w=800&h=600&fit=crop&auto=format',
    'londonuk': 'https://images.unsplash.com/photo-1513635269975-59663e0ac1ad?w=800&h=600&fit=crop&auto=format',
    'uk': 'https://images.unsplash.com/photo-1513635269975-59663e0ac1ad?w=800&h=600&fit=crop&auto=format',
    'unitedkingdom': 'https://images.unsplash.com/photo-1513635269975-59663e0ac1ad?w=800&h=600&fit=crop&auto=format',
    
    // Additional cities
    'newyork': 'https://images.unsplash.com/photo-1496442226666-8d4d0e62e6e9?w=800&h=600&fit=crop&auto=format',
    'istanbul': 'https://images.unsplash.com/photo-1524231757912-21f4fe3a7200?w=800&h=600&fit=crop&auto=format',
    'rome': 'https://images.unsplash.com/photo-1515542622106-78bda8ba0e5b?w=800&h=600&fit=crop&auto=format',
    'amsterdam': 'https://images.unsplash.com/photo-1534351590666-13e3e96b5017?w=800&h=600&fit=crop&auto=format',
    'berlin': 'https://images.unsplash.com/photo-1560969184-10fe8719e047?w=800&h=600&fit=crop&auto=format',
    'prague': 'https://images.unsplash.com/photo-1541849546-216549ae216d?w=800&h=600&fit=crop&auto=format',
    'vienna': 'https://images.unsplash.com/photo-1516550135131-fe3dcb0bedc7?w=800&h=600&fit=crop&auto=format',
    'lisbon': 'https://images.unsplash.com/photo-1555881400-74d7acaacd8b?w=800&h=600&fit=crop&auto=format'
  };

  constructor() { }

  getProfileImage(): string {
    return this.fallbackImages.profile;
  }

  getCoverImage(): string {
    return this.fallbackImages.cover;
  }

  getDestinationImage(destination: string): string {
    if (!destination) return this.fallbackImages.destination;
    
    // Clean the destination string - remove spaces, commas, and convert to lowercase
    const cleanKey = destination.toLowerCase()
      .replace(/[,\s]+/g, '')
      .replace(/\./g, '');
    
    // Try exact match first
    if (this.destinationImages[cleanKey]) {
      return this.destinationImages[cleanKey];
    }
    
    // Try partial matches for city names
    for (const key of Object.keys(this.destinationImages)) {
      if (cleanKey.includes(key) || key.includes(cleanKey)) {
        return this.destinationImages[key];
      }
    }
    
    // Return default destination image
    return this.fallbackImages.destination;
  }

  getPlaceholderImage(width: number = 300, height: number = 200, text: string = 'Image'): string {
    return `data:image/svg+xml;base64,${btoa(`
      <svg width="${width}" height="${height}" viewBox="0 0 ${width} ${height}" fill="none" xmlns="http://www.w3.org/2000/svg">
        <rect width="${width}" height="${height}" fill="#6366F1"/>
        <text x="${width/2}" y="${height/2}" text-anchor="middle" fill="white" font-size="16" font-family="Arial">${text}</text>
      </svg>
    `)}`;
  }

  // Handle image loading errors
  onImageError(event: any, fallbackType: 'profile' | 'destination' | 'cover' = 'destination'): void {
    console.log(`Image loading failed, using fallback for ${fallbackType}`);
    
    // Try fallback image first
    if (event.target.src !== this.fallbackImages[fallbackType]) {
      event.target.src = this.fallbackImages[fallbackType];
      return;
    }
    
    // If fallback also fails, use a generated placeholder
    if (fallbackType === 'destination') {
      const placeholderSvg = this.getPlaceholderImage(300, 200, 'Travel');
      event.target.src = placeholderSvg;
    } else if (fallbackType === 'profile') {
      event.target.src = this.fallbackImages.profile;
    } else {
      event.target.src = this.getPlaceholderImage(1200, 400, 'Cover Image');
    }
  }

  // Alternative method to get a placeholder with better URLs
  getBackupDestinationImage(): string {
    return 'https://images.unsplash.com/photo-1469474968028-56623f02e42e?w=800&h=600&fit=crop&auto=format';
  }
}
