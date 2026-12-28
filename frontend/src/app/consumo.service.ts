import { Injectable } from '@angular/core';
import { Observable, of, delay } from 'rxjs';
import { ListaEventos, Resumo } from './modelos';

@Injectable({ providedIn: 'root' })
export class ConsumoService {
  // versão de mentira: devolve dados fixos depois de 0,8 s
  resumo(dev: string, mes: string): Observable<Resumo> {
    return of({
      developer_id: dev,
      month: mes,
      total_cost_usd: 33.23,
      total_events: 3,
      by_tool: {
        devin: { quantity: 14.5, cost_usd: 32.63, events: 2 },
        copilot: { quantity: 15, cost_usd: 0.6, events: 1 },
      },
      last_activity: '2026-12-20T10:00:00Z',
    }).pipe(delay(800));
  }

  eventos(dev: string, limite = 20): Observable<ListaEventos> {
    return of({
      items: [
        { event_id: '55555555-5555-4555-8555-555555555555', tool: 'devin', quantity: 12.5, cost_usd: 28.13, timestamp: '2026-12-20T10:00:00Z' },
        { event_id: '11111111-1111-4111-8111-111111111111', tool: 'devin', quantity: 2, cost_usd: 4.5, timestamp: '2026-12-15T10:30:00Z' },
        { event_id: '22222222-2222-4222-8222-222222222222', tool: 'copilot', quantity: 15, cost_usd: 0.6, timestamp: '2026-12-15T09:12:00Z' },
      ],
    }).pipe(delay(800));
  }
}