import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { App, Evento } from './app';

// dados de mentira para os testes
const dados: Evento[] = [
  { event_id: '1', developer_id: 'ana', tool: 'devin', quantity: 2, cost_usd: 4.5, timestamp: '2026-12-15T10:30:00Z' },
  { event_id: '2', developer_id: 'ana', tool: 'copilot', quantity: 15, cost_usd: 0.6, timestamp: '2026-12-20T09:12:00Z' },
  { event_id: '3', developer_id: 'ana', tool: 'devin', quantity: 100, cost_usd: 999, timestamp: '2026-11-30T23:59:00Z' }, // outro mês
  { event_id: '4', developer_id: 'bruno', tool: 'devin', quantity: 100, cost_usd: 999, timestamp: '2026-12-10T10:00:00Z' }, // outra pessoa
];

describe('App', () => {
  let app: App;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [App],
      providers: [provideHttpClient(), provideHttpClientTesting()], // API de mentira
    });
    app = TestBed.createComponent(App).componentInstance;
    http = TestBed.inject(HttpTestingController);
  });

  it('busca os eventos na API ao abrir e guarda do mais recente para o mais antigo', () => {
    const pedido = http.expectOne('http://localhost:8080/events');
    expect(pedido.request.method).toBe('GET');

    pedido.flush(dados); // a "API" responde com os dados de mentira

    expect(app.eventos().length).toBe(4);
    expect(app.eventos()[0].timestamp).toBe('2026-12-20T09:12:00Z');
  });

  it('soma só os eventos do developer e do mês escolhidos', () => {
    app.eventos.set(dados);
    app.filtro_dev.set('ana');
    app.filtro_mes.set('2026-12');

    expect(app.soma_total_casos()).toBe(2);
    expect(app.soma_quantity_devin()).toBe(2);
    expect(app.soma_custo_devin()).toBeCloseTo(4.5);
    expect(app.soma_quantity_copilot()).toBe(15);
    expect(app.soma_custo_bedrock()).toBe(0);
    expect(app.recentes().length).toBe(2);
  });

  it('com o filtro de developer vazio, considera todo mundo', () => {
    app.eventos.set(dados);
    app.filtro_dev.set('');
    app.filtro_mes.set('2026-12');

    expect(app.soma_total_casos()).toBe(3); // ana (2) + bruno (1)
  });
});