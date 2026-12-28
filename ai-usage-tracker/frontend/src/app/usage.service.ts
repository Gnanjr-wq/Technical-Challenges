import { Injectable, inject } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { EventList, UsageSummary } from './models';

@Injectable({ providedIn: 'root' })
export class UsageService {
  private readonly http = inject(HttpClient);

  getDevelopers(): Observable<{items: string[]}> {
    return this.http.get<{items: string[]}>('/api/developers');
  }

  getDashboard(id: string, month: string): Observable<UsageSummary & EventList> {
    return this.http.get<UsageSummary & EventList>(
      '/api/developers/' + encodeURIComponent(id) + '/summary',
      { params: { month, include: 'events' } }
    );
  }

  // Nginx (Docker) and the Angular dev proxy forward /api to Go.
  getSummary(developerId: string, month: string): Observable<UsageSummary> {
    const params = new HttpParams().set('month', month);
    return this.http.get<UsageSummary>(
      '/api/developers/' + encodeURIComponent(developerId) + '/summary', { params }
    );
  }

  getEvents(developerId: string, limit = 20): Observable<EventList> {
    const params = new HttpParams().set('limit', limit);
    return this.http.get<EventList>(
      '/api/developers/' + encodeURIComponent(developerId) + '/events', { params }
    );
  }
}
