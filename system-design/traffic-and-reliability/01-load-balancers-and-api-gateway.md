# Traffic — 01: Load Balancers & API Gateway

## Request Flow
`Client → DNS → CDN / WAF → Load Balancer → API Gateway → Services`

## L4 vs L7 Load Balancer
- **L4 (TCP/UDP — e.g., AWS NLB):** forwards packets without reading HTTP headers — ultra-low latency, massive throughput.
- **L7 (HTTP/HTTPS — e.g., AWS ALB, Nginx):** inspects path, host, headers, cookies; terminates TLS; supports canary/blue-green routing.

## Common Algorithms
- **Round Robin / Weighted Round Robin**
- **Least Connections** (great when request durations vary)
- **IP Hash / Consistent Hash** (sticky routing)

## API Gateway Responsibilities
- Authentication & authorization (JWT verification)
- Rate limiting & quotas
- Request routing, versioning, transformation
- TLS termination, CORS, request IDs & observability
