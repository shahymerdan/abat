# Fashion Shop

React + Go e-commerce platform.

## Stack
- Frontend: Next.js 14 (App Router) + TypeScript + Tailwind
- Backend: Go + Gorilla Mux + PostgreSQL
- Infra: VPS + Nginx + PM2

## Dev workflow
1. Edit locally with Claude Code
2. `git push origin feat/<branch>`
3. SSH into VPS → `git pull` → restart services
