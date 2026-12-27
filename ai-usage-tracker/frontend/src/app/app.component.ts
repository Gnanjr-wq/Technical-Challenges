import { Component, inject, signal } from '@angular/core';
import { CurrencyPipe, DatePipe, DecimalPipe } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { HttpErrorResponse } from '@angular/common/http';
import { forkJoin, finalize } from 'rxjs';
import { UsageService } from './usage.service';
import type { Tool, UsageEvent, UsageSummary } from './models';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [FormsModule, CurrencyPipe, DatePipe, DecimalPipe],
  templateUrl: './app.component.html',
  styleUrl: './app.component.css'
})
export class AppComponent {
  private readonly api = inject(UsageService);
  readonly loading = signal(false);
  readonly error = signal('');
  readonly notFound = signal(false);
  readonly summary = signal<UsageSummary | null>(null);
  readonly events = signal<UsageEvent[]>([]);
  readonly tools: { key: Tool; name: string; unit: string }[] = [
    { key: 'devin', name: 'Devin', unit: 'ACUs' },
    { key: 'copilot', name: 'GitHub Copilot', unit: 'Requisições' },
    { key: 'bedrock', name: 'Amazon Bedrock', unit: 'Tokens' }
  ];

  developerId = 'dev-123';
  month = new Date().toISOString().slice(0, 7);

  search(): void {
    const id = this.developerId.trim();
    if (!id || !/^\d{4}-(0[1-9]|1[0-2])$/.test(this.month)) {
      this.summary.set(null);
      this.events.set([]);
      this.notFound.set(false);
      this.error.set('Informe um developer ID e um mês válidos.');
      return;
    }
    this.loading.set(true);
    this.error.set('');
    this.notFound.set(false);
    this.summary.set(null);
    this.events.set([]);
    forkJoin({
      summary: this.api.getSummary(id, this.month),
      events: this.api.getEvents(id)
    }).pipe(finalize(() => this.loading.set(false))).subscribe({
      next: result => {
        this.summary.set(result.summary);
        this.events.set(result.events.items);
      },
      error: (err: HttpErrorResponse) => {
        if (err.status === 404) {
          this.notFound.set(true);
        } else {
          this.error.set('Não foi possível consultar os dados. Verifique a API e tente novamente.');
        }
      }
    });
  }

  toolName(key: Tool): string {
    return this.tools.find(t => t.key === key)?.name ?? key;
  }
  toolUnit(key: Tool): string {
    return this.tools.find(t => t.key === key)?.unit ?? '';
  }
}
