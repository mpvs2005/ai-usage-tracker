import { Component, computed, inject, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { DatePipe } from '@angular/common';
import { FormsModule } from '@angular/forms';

// o formato de cada evento que vem da API (igual à struct Evento do Go)
export interface Evento {
  event_id: string;
  developer_id: string;
  tool: string;
  quantity: number;
  cost_usd: number;
  timestamp: string;
}

@Component({
  selector: 'app-root',
  imports: [FormsModule, DatePipe],
  templateUrl: './app.html',
  styleUrl: './app.css',
})
export class App {
  private http = inject(HttpClient);

  // ---------- dados e filtros ----------

  eventos = signal<Evento[]>([]); // onde os dados ficam guardados
  filtro_dev = signal('');        // valor digitado no filtro
  filtro_mes = signal(new Date().toISOString().slice(0, 7)); // mês escolhido, ex.: 2026-12

  // true quando tem algo digitado, false quando está vazio
  temFiltro = computed(() => this.filtro_dev() !== '');

  valor_total_loop = 0;

  // ---------- carregar da API ----------

  constructor() {
    this.carregar(); // busca assim que a tela abre
  }

  carregar() {
    this.http.get<Evento[]>('http://localhost:8080/events')
      .subscribe((r) => {
        r.sort((a, b) => b.timestamp.localeCompare(a.timestamp)); // mais recente primeiro
        this.eventos.set(r); // guarda tudo que veio da API
      });
  }

  // ---------- total ----------

  soma_total() {
    var const_total = 0;
    const dados_atuais = this.eventos();

    for (let i = 0; i < dados_atuais.length; i++) {
      if ((this.filtro_dev() === '' || dados_atuais[i].developer_id.includes(this.filtro_dev()))
        && (this.filtro_mes() === '' || dados_atuais[i].timestamp.startsWith(this.filtro_mes()))) {
        const_total += dados_atuais[i].quantity;
      }
    }
    return const_total;
  }

  // ---------- total de casos ----------

  soma_total_casos() {
    var const_total = 0;
    const dados_atuais = this.eventos();

    for (let i = 0; i < dados_atuais.length; i++) {
      if ((this.filtro_dev() === '' || dados_atuais[i].developer_id.includes(this.filtro_dev()))
        && (this.filtro_mes() === '' || dados_atuais[i].timestamp.startsWith(this.filtro_mes()))) {
        const_total++;
      }
    }
    return const_total;
  }

  // ---------- copilot ----------

  soma_quantity_copilot(): number {
    var quantity_copilot = 0;
    const dados_atuais = this.eventos();
    for (let i = 0; i < dados_atuais.length; i++) {
      if (dados_atuais[i].tool == "copilot"
        && (this.filtro_dev() === '' || dados_atuais[i].developer_id.includes(this.filtro_dev()))
        && (this.filtro_mes() === '' || dados_atuais[i].timestamp.startsWith(this.filtro_mes()))) {
        quantity_copilot += dados_atuais[i].quantity;
      }
    }
    return quantity_copilot;
  }

  soma_custo_copilot(): number {
    var custo_copilot = 0;
    const dados_atuais = this.eventos();
    for (let i = 0; i < dados_atuais.length; i++) {
      if (dados_atuais[i].tool == "copilot"
        && (this.filtro_dev() === '' || dados_atuais[i].developer_id.includes(this.filtro_dev()))
        && (this.filtro_mes() === '' || dados_atuais[i].timestamp.startsWith(this.filtro_mes()))) {
        custo_copilot += dados_atuais[i].cost_usd;
      }
    }
    return custo_copilot;
  }

  // ---------- devin ----------

  soma_quantity_devin(): number {
    var quantity_devin = 0;
    const dados_atuais = this.eventos();
    for (let i = 0; i < dados_atuais.length; i++) {
      if (dados_atuais[i].tool == "devin"
        && (this.filtro_dev() === '' || dados_atuais[i].developer_id.includes(this.filtro_dev()))
        && (this.filtro_mes() === '' || dados_atuais[i].timestamp.startsWith(this.filtro_mes()))) {
        quantity_devin += dados_atuais[i].quantity;
      }
    }
    return quantity_devin;
  }

  soma_custo_devin(): number {
    var custo_devin = 0;
    const dados_atuais = this.eventos();
    for (let i = 0; i < dados_atuais.length; i++) {
      if (dados_atuais[i].tool == "devin"
        && (this.filtro_dev() === '' || dados_atuais[i].developer_id.includes(this.filtro_dev()))
        && (this.filtro_mes() === '' || dados_atuais[i].timestamp.startsWith(this.filtro_mes()))) {
        custo_devin += dados_atuais[i].cost_usd;
      }
    }
    return custo_devin;
  }

  // ---------- bedrock ----------

  soma_quantity_bedrock(): number {
    var quantity_bedrock = 0;
    const dados_atuais = this.eventos();
    for (let i = 0; i < dados_atuais.length; i++) {
      if (dados_atuais[i].tool == "bedrock"
        && (this.filtro_dev() === '' || dados_atuais[i].developer_id.includes(this.filtro_dev()))
        && (this.filtro_mes() === '' || dados_atuais[i].timestamp.startsWith(this.filtro_mes()))) {
        quantity_bedrock += dados_atuais[i].quantity;
      }
    }
    return quantity_bedrock;
  }

  soma_custo_bedrock(): number {
    var custo_bedrock = 0;
    const dados_atuais = this.eventos();
    for (let i = 0; i < dados_atuais.length; i++) {
      if (dados_atuais[i].tool == "bedrock"
        && (this.filtro_dev() === '' || dados_atuais[i].developer_id.includes(this.filtro_dev()))
        && (this.filtro_mes() === '' || dados_atuais[i].timestamp.startsWith(this.filtro_mes()))) {
        custo_bedrock += dados_atuais[i].cost_usd;
      }
    }
    return custo_bedrock;
  }

  // ---------- mais recentes ----------

  recentes(): Evento[] {
    const filtrados = [];
    const dados_atuais = this.eventos();
    for (let i = 0; i < dados_atuais.length; i++) {
      if ((this.filtro_dev() === '' || dados_atuais[i].developer_id.includes(this.filtro_dev()))
        && (this.filtro_mes() === '' || dados_atuais[i].timestamp.startsWith(this.filtro_mes()))) {
        filtrados.push(dados_atuais[i]); // guarda só os que batem com os filtros
      }
    }
    return filtrados.slice(0, 5); // pega os 5 mais recentes
  }
}