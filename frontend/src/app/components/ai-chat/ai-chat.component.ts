import { AfterViewChecked, Component, ElementRef, ViewChild, inject } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { AiService } from '../../services/ai.service';
import { ChatPanelService } from '../../core/chat-panel.service';

interface ChatMessage {
  role: 'user' | 'assistant';
  text: string;
  /** The model was unreachable and a canned answer was used. */
  fallback?: boolean;
  error?: boolean;
}

// The chat endpoint is single-turn, so recent turns are sent as context to let
// follow-up questions ("what about the food there?") make sense.
const HISTORY_TURNS = 6;

/** Floating AI travel assistant, available on every signed-in page. */
@Component({
  selector: 'app-ai-chat',
  imports: [FormsModule],
  templateUrl: './ai-chat.component.html',
  styleUrl: './ai-chat.component.css'
})
export class AiChatComponent implements AfterViewChecked {
  @ViewChild('messageList') private messageList?: ElementRef<HTMLDivElement>;

  readonly panel = inject(ChatPanelService);
  private aiService = inject(AiService);

  messages: ChatMessage[] = [{
    role: 'assistant',
    text: "Hi! I'm your AI travel assistant. Ask me about destinations, safety tips for solo travel, budgets, food or things to do."
  }];
  draft = '';
  sending = false;
  private scrollPending = false;

  readonly suggestions = [
    'Safest cities in Europe for a first solo trip?',
    'How much should I budget per day in Lisbon?',
    'Tips for meeting other travellers when travelling alone'
  ];

  ngAfterViewChecked(): void {
    if (this.scrollPending && this.messageList) {
      const el = this.messageList.nativeElement;
      el.scrollTop = el.scrollHeight;
      this.scrollPending = false;
    }
  }

  send(text: string = this.draft): void {
    const message = text.trim();
    if (!message || this.sending) return;

    const history = this.messages
      .filter(m => !m.error)
      .slice(-HISTORY_TURNS)
      .map(m => ({ role: m.role, text: m.text }));

    this.messages.push({ role: 'user', text: message });
    this.draft = '';
    this.sending = true;
    this.scrollPending = true;

    this.aiService.chat(message, { conversation: history }).subscribe({
      next: response => {
        this.messages.push({
          role: 'assistant',
          text: response?.response || 'Sorry, I have no answer for that.',
          fallback: response?.source === 'fallback'
        });
        this.sending = false;
        this.scrollPending = true;
      },
      error: error => {
        this.messages.push({
          role: 'assistant',
          text: error?.error?.error ?? 'I could not reach the assistant. Please try again in a moment.',
          error: true
        });
        this.sending = false;
        this.scrollPending = true;
      }
    });
  }

  onKeydown(event: KeyboardEvent): void {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      this.send();
    }
  }
}
