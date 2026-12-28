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

  readonly developers = signal<string[]>([]);
  readonly directoryError = signal(false);
  readonly pending = signal(false);
  readonly monthly = signal<UsageEvent[]>([]);
  readonly recent = signal(false);
  selected = '';
  developerId = '';

  ngOnInit(): void { this.refresh(); }

  refresh(): void {
    if (this.pending() || this.loading()) return;
    this.pending.set(true);
    this.directoryError.set(false);
    this.api.getDevelopers().pipe(finalize(() => this.pending.set(false))).subscribe({
      next: ({items}) => {
        this.developers.set(items);
        if (!items.includes(this.selected)) {
          this.choose(items.includes('dev-123') ? 'dev-123' : (items[0] ?? ''));
        }
      },
      error: () => { this.directoryError.set(true); this.choose(''); }
    });
  }

  clearResult(): void {
    this.summary.set(null);
    this.events.set([]);
    this.monthly.set([]);
    this.notFound.set(false);
    this.error.set('');
    this.recent.set(false);
  }

  choose(id: string): void {
    this.clearResult();
    this.selected = this.developerId = id;
    if (id && this.month) this.search();
  }

  month = new Date().toISOString().slice(0, 7);

  search(): void {
    if (this.loading()) return;
    this.clearResult();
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
      summary: this.api.getDashboard(id, this.month),
      events: this.api.getEvents(id)
    }).pipe(finalize(() => this.loading.set(false))).subscribe({
      next: result => {
        this.summary.set(result.summary);
        this.monthly.set(result.summary.items);
        this.recent.set(result.summary.total_events === 0);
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
