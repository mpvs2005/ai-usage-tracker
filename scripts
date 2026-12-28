#!/bin/bash
# Popula a API com eventos para a demonstração.
# Uso: bash scripts/seed.sh   (com o docker compose up rodando)
# Outra URL: API_URL=http://outro:8080 bash scripts/seed.sh

API_URL="${API_URL:-http://localhost:8080}"

# ---------- espera a API ficar pronta ----------
echo "Esperando a API em $API_URL ..."
for i in $(seq 1 30); do
  if curl -s -o /dev/null -w "%{http_code}" "$API_URL/health" | grep -q 200; then
    echo "API pronta!"
    break
  fi
  if [ "$i" -eq 30 ]; then
    echo "A API não respondeu. Rode 'docker compose up' antes."
    exit 1
  fi
  sleep 2
done

# ---------- função que envia um evento ----------
# $1 = descrição, $2 = JSON do evento
enviar() {
  status=$(curl -s -o /tmp/seed_resposta.txt -w "%{http_code}" \
    -X POST "$API_URL/events" \
    -H "Content-Type: application/json" \
    -d "$2")
  echo "[$status] $1"
  if [ "$status" != "201" ]; then
    cat /tmp/seed_resposta.txt
    echo
  fi
}

echo
echo "===== 18 eventos válidos (esperado: 201) ====="
# 3 developers x 3 ferramentas x 3 meses (outubro, novembro e dezembro de 2026)
# custo: devin = 2.25 por ACU | copilot = 0.04 por requisição | bedrock = 0.000382 por token

# --- dev-ana ---
enviar "dev-ana    devin    out" '{"event_id":"a1000000-0000-4000-8000-000000000001","developer_id":"dev-ana","tool":"devin","quantity":4,"cost_usd":9.00,"timestamp":"2026-10-05T10:00:00Z"}'
enviar "dev-ana    copilot  out" '{"event_id":"a1000000-0000-4000-8000-000000000002","developer_id":"dev-ana","tool":"copilot","quantity":120,"cost_usd":4.80,"timestamp":"2026-10-18T14:30:00Z"}'
enviar "dev-ana    bedrock  nov" '{"event_id":"a1000000-0000-4000-8000-000000000003","developer_id":"dev-ana","tool":"bedrock","quantity":50000,"cost_usd":19.10,"timestamp":"2026-11-10T09:15:00Z"}'
enviar "dev-ana    devin    dez" '{"event_id":"a1000000-0000-4000-8000-000000000004","developer_id":"dev-ana","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-15T10:30:00Z"}'
enviar "dev-ana    copilot  dez" '{"event_id":"a1000000-0000-4000-8000-000000000005","developer_id":"dev-ana","tool":"copilot","quantity":15,"cost_usd":0.60,"timestamp":"2026-12-15T09:12:00Z"}'
enviar "dev-ana    bedrock  dez" '{"event_id":"a1000000-0000-4000-8000-000000000006","developer_id":"dev-ana","tool":"bedrock","quantity":152000,"cost_usd":58.06,"timestamp":"2026-12-20T16:45:00Z"}'

# --- dev-bruno ---
enviar "dev-bruno  copilot  out" '{"event_id":"b2000000-0000-4000-8000-000000000001","developer_id":"dev-bruno","tool":"copilot","quantity":300,"cost_usd":12.00,"timestamp":"2026-10-02T08:00:00Z"}'
enviar "dev-bruno  devin    nov" '{"event_id":"b2000000-0000-4000-8000-000000000002","developer_id":"dev-bruno","tool":"devin","quantity":8,"cost_usd":18.00,"timestamp":"2026-11-03T11:20:00Z"}'
enviar "dev-bruno  copilot  nov" '{"event_id":"b2000000-0000-4000-8000-000000000003","developer_id":"dev-bruno","tool":"copilot","quantity":250,"cost_usd":10.00,"timestamp":"2026-11-21T15:00:00Z"}'
enviar "dev-bruno  bedrock  nov" '{"event_id":"b2000000-0000-4000-8000-000000000004","developer_id":"dev-bruno","tool":"bedrock","quantity":80000,"cost_usd":30.56,"timestamp":"2026-11-28T17:40:00Z"}'
enviar "dev-bruno  devin    dez" '{"event_id":"b2000000-0000-4000-8000-000000000005","developer_id":"dev-bruno","tool":"devin","quantity":2,"cost_usd":4.50,"timestamp":"2026-12-08T10:10:00Z"}'
enviar "dev-bruno  copilot  dez" '{"event_id":"b2000000-0000-4000-8000-000000000006","developer_id":"dev-bruno","tool":"copilot","quantity":90,"cost_usd":3.60,"timestamp":"2026-12-22T13:05:00Z"}'

# --- dev-carla ---
enviar "dev-carla  bedrock  out" '{"event_id":"c3000000-0000-4000-8000-000000000001","developer_id":"dev-carla","tool":"bedrock","quantity":200000,"cost_usd":76.40,"timestamp":"2026-10-12T09:00:00Z"}'
enviar "dev-carla  devin    out" '{"event_id":"c3000000-0000-4000-8000-000000000002","developer_id":"dev-carla","tool":"devin","quantity":20,"cost_usd":45.00,"timestamp":"2026-10-25T16:00:00Z"}'
enviar "dev-carla  copilot  nov" '{"event_id":"c3000000-0000-4000-8000-000000000003","developer_id":"dev-carla","tool":"copilot","quantity":40,"cost_usd":1.60,"timestamp":"2026-11-14T10:45:00Z"}'
enviar "dev-carla  devin    dez" '{"event_id":"c3000000-0000-4000-8000-000000000004","developer_id":"dev-carla","tool":"devin","quantity":6,"cost_usd":13.50,"timestamp":"2026-12-03T14:20:00Z"}'
enviar "dev-carla  bedrock  dez" '{"event_id":"c3000000-0000-4000-8000-000000000005","developer_id":"dev-carla","tool":"bedrock","quantity":30000,"cost_usd":11.46,"timestamp":"2026-12-11T11:00:00Z"}'
enviar "dev-carla  copilot  dez" '{"event_id":"c3000000-0000-4000-8000-000000000006","developer_id":"dev-carla","tool":"copilot","quantity":500,"cost_usd":20.00,"timestamp":"2026-12-19T18:30:00Z"}'

echo
echo "===== 3 eventos inválidos (esperado: 400 com a lista de erros) ====="
enviar "inválido: vários campos errados" '{"event_id":"nao-e-uuid","developer_id":"","tool":"chatgpt","quantity":0,"cost_usd":-5,"timestamp":"2026-12-15T10:30:00Z"}'
enviar "inválido: data no futuro"        '{"event_id":"d4000000-0000-4000-8000-000000000001","developer_id":"dev-ana","tool":"devin","quantity":1,"cost_usd":2.25,"timestamp":"2099-01-01T00:00:00Z"}'
enviar "inválido: data fora do ISO-8601" '{"event_id":"d4000000-0000-4000-8000-000000000002","developer_id":"dev-ana","tool":"copilot","quantity":10,"cost_usd":0.40,"timestamp":"15/12/2026"}'

echo
echo "Pronto! Abra http://localhost:4200 e procure por dev-ana, dev-bruno ou dev-carla."
