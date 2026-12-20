# Optional Python AI Worker Layer

TeamBoard keeps the core platform strictly **Go + Vue 3 + SQLite/PostgreSQL** with zero Python runtime dependency.
Future AI features (smart task breakdown, workload balancing, weekly summary generation) live in this directory as an isolated optional worker that communicates with the Go server over authenticated HTTP/Webhook calls.
