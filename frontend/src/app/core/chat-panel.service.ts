import { Injectable, signal } from '@angular/core';

/** Opens and closes the floating AI chat panel from anywhere in the app. */
@Injectable({ providedIn: 'root' })
export class ChatPanelService {
  readonly isOpen = signal(false);

  open(): void {
    this.isOpen.set(true);
  }

  close(): void {
    this.isOpen.set(false);
  }

  toggle(): void {
    this.isOpen.update(open => !open);
  }
}
