import { Routes } from '@angular/router';
import { authGuard } from './core/auth.guard';
import { HomeComponent } from './pages/home/home.component';
import { LoginComponent } from './pages/login/login.component';
import { DashboardComponent } from './pages/dashboard/dashboard.component';
import { TripsComponent } from './pages/trips/trips.component';
import { TripDetailComponent } from './pages/trip-detail/trip-detail.component';
import { TripPlannerComponent } from './components/trip-planner/trip-planner.component';
import { DiscoverComponent } from './pages/discover/discover.component';
import { ProfileComponent } from './pages/profile/profile.component';

export const routes: Routes = [
  { path: '', component: HomeComponent, title: 'SoloTravellers' },
  { path: 'login', component: LoginComponent, title: 'Sign in · SoloTravellers' },
  { path: 'dashboard', component: DashboardComponent, canActivate: [authGuard], title: 'Dashboard · SoloTravellers' },
  { path: 'trips', component: TripsComponent, canActivate: [authGuard], title: 'My trips · SoloTravellers' },
  { path: 'trips/new', component: TripPlannerComponent, canActivate: [authGuard], title: 'Plan a trip · SoloTravellers' },
  { path: 'trips/:id', component: TripDetailComponent, canActivate: [authGuard], title: 'Trip · SoloTravellers' },
  { path: 'discover', component: DiscoverComponent, title: 'Discover · SoloTravellers' },
  { path: 'profile', component: ProfileComponent, canActivate: [authGuard], title: 'Profile · SoloTravellers' },
  { path: '**', redirectTo: '' }
];
