import { Component } from '@angular/core';
import { AsyncPipe } from '@angular/common';
import { Router, RouterOutlet, RouterLink, RouterLinkActive } from '@angular/router';
import { AuthService } from './services/auth.service';
import { User, UserService } from './services/user.service';
import { AiChatComponent } from './components/ai-chat/ai-chat.component';
import { Observable } from 'rxjs';

@Component({
  selector: 'app-root',
  imports: [RouterOutlet, RouterLink, RouterLinkActive, AsyncPipe, AiChatComponent],
  templateUrl: './app.component.html',
  styleUrl: './app.component.css'
})
export class AppComponent {
  title = 'SoloTravellers';

  isAuthenticated$: Observable<boolean>;
  user$: Observable<User | null>;

  constructor(
    private authService: AuthService,
    userService: UserService,
    private router: Router
  ) {
    this.isAuthenticated$ = authService.isAuthenticated$;
    this.user$ = userService.currentUser$;
  }

  readonly year = new Date().getFullYear();

  logout(): void {
    this.authService.logout();
    this.router.navigate(['/login']);
  }
}
