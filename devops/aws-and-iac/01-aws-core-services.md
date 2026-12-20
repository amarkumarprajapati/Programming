# AWS — 01: Core Cloud Services

| Category | Service | Purpose |
| --- | --- | --- |
| **Networking** | **VPC** | Isolated virtual network (public/private subnets, IGW, NAT Gateway) |
| **Identity** | **IAM** | Users, roles, least-privilege policies (prefer IAM roles over static keys) |
| **Firewall** | **Security Groups / NACLs** | Stateful (instance/Pod) vs stateless (subnet) rules |
| **Compute** | **EC2 / ECS / EKS / Lambda** | VMs / managed containers / managed K8s / serverless |
| **Load Balancing** | **ALB / NLB** | L7 HTTP(S) routing + TLS / L4 TCP/UDP |
| **DNS & CDN** | **Route 53 / CloudFront** | DNS + health checks / global edge cache + WAF |
| **Storage** | **S3 / EBS / EFS** | Object / block / shared NFS storage |
| **Databases** | **RDS / Aurora / DynamoDB** | Managed SQL / serverless NoSQL |
| **Caching** | **ElastiCache** | Managed Redis / Valkey / Memcached |
| **Messaging** | **SQS / SNS / EventBridge** | Queues / pub-sub fan-out / event bus |
| **Registry & Secrets** | **ECR / Secrets Manager** | Docker registry / rotated secrets |

## Standard Production VPC Layout
- **Public subnets:** ALB, NAT Gateway.
- **Private app subnets:** ECS/EKS nodes, workers, Lambda.
- **Private isolated subnets:** RDS PostgreSQL, ElastiCache Redis (no direct internet access).
