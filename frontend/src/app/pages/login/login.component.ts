import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, Router } from '@angular/router';
import { AuthService } from '../../services/auth.service';

@Component({
  selector: 'app-login',
  imports: [CommonModule, FormsModule],
  templateUrl: './login.component.html',
  styleUrl: './login.component.css'
})
export class LoginComponent {
  mode: 'login' | 'register' = 'login';
  email = '';
  password = '';
  firstName = '';
  lastName = '';
  submitting = false;
  error = '';
  successMessage = '';

  constructor(
    private authService: AuthService,
    private router: Router,
    private route: ActivatedRoute
  ) {
    if (this.authService.isLoggedIn()) {
      this.router.navigateByUrl(this.returnUrl);
    }
  }

  private get returnUrl(): string {
    const url = this.route.snapshot.queryParamMap.get('returnUrl');
    // Only follow in-app paths so the parameter can't redirect off-site.
    return url && url.startsWith('/') && !url.startsWith('//') ? url : '/dashboard';
  }

  setMode(mode: 'login' | 'register'): void {
    this.mode = mode;
    this.error = '';
    this.successMessage = '';
  }

  submit(): void {
    if (this.submitting) {
      return;
    }
    this.submitting = true;
    this.error = '';
    this.successMessage = '';

    if (this.mode === 'login') {
      this.authService.login(this.email, this.password).subscribe({
        next: () => this.router.navigateByUrl(this.returnUrl),
        error: (err) => {
          this.submitting = false;
          this.error = this.messageFor(err);
        }
      });
      return;
    }

    this.authService.register({
      email: this.email,
      password: this.password,
      firstName: this.firstName,
      lastName: this.lastName
    }).subscribe({
      next: () => {
        this.submitting = false;
        this.password = '';
        this.mode = 'login';
        this.successMessage = 'Registration successful! A welcome email is on its way — sign in below.';
      },
      error: (err) => {
        this.submitting = false;
        this.error = this.messageFor(err);
      }
    });
  }

  private messageFor(err: { status?: number; error?: { error?: string } }): string {
    if (err.status === 0) {
      return 'Cannot reach the server. Please try again in a moment.';
    }
    if (err.status === 401) {
      return 'Incorrect email or password.';
    }
    if (err.status === 409) {
      return 'An account with this email already exists.';
    }
    return err.error?.error ?? 'Something went wrong. Please try again.';
  }
}
