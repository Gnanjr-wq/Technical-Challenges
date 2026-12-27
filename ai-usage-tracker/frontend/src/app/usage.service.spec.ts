import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { UsageService } from './usage.service';
import type { UsageSummary } from './models';

describe('UsageService', () => {
  let service: UsageService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()]
    });
    service = TestBed.inject(UsageService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('consulta o resumo mensal usando parâmetros HTTP', () => {
    const expected: UsageSummary = {
      developer_id: 'dev-123', month: '2026-12', total_cost_usd: 0,
      total_events: 0, last_activity: null,
      by_tool: {
        devin: { quantity: 0, cost_usd: 0, events: 0 },
        copilot: { quantity: 0, cost_usd: 0, events: 0 },
        bedrock: { quantity: 0, cost_usd: 0, events: 0 }
      }
    };
    let result: UsageSummary | undefined;
    service.getSummary('dev-123', '2026-12').subscribe(data => result = data);
    const req = http.expectOne('/api/developers/dev-123/summary?month=2026-12');
    expect(req.request.method).toBe('GET');
    req.flush(expected);
    expect(result).toEqual(expected);
  });

  it('solicita os eventos com limite informado', () => {
    service.getEvents('dev-123', 3).subscribe(data => expect(data.items).toHaveLength(0));
    const req = http.expectOne('/api/developers/dev-123/events?limit=3');
    expect(req.request.method).toBe('GET');
    req.flush({ items: [] });
  });
});
