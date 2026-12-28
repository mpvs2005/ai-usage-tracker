export interface PorFerramenta {
  quantity: number;
  cost_usd: number;
  events: number;
}

export interface Resumo {
  developer_id: string;
  month: string;
  total_cost_usd: number;
  total_events: number;
  by_tool: Record<string, PorFerramenta>; // igual a um map no Go
  last_activity: string;
}

export interface Evento {
  event_id: string;
  tool: string;
  quantity: number;
  cost_usd: number;
  timestamp: string;
}

export interface ListaEventos {
  items: Evento[];
}