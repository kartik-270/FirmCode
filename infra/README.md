 # Infrastructure (Terraform)

## Layout
- `modules/network/` — VPC, public/private subnets, security groups, optional NAT Gateway
- `modules/ecs_eks/` — Amazon ECS cluster (`$0` control-plane fee) supporting Free-Tier EC2 (`ecs_ec2_free_tier`) or Fargate (`ecs_fargate`)
- `modules/aurora_rds/` — PostgreSQL 16 supporting Free-Tier RDS (`rds_free_tier`: `db.t3.micro`, 20 GB) or Aurora Serverless v2 (`aurora_serverless`)
- `modules/kms_s3/` — S3 artifact bucket with lifecycle expiry + optional KMS CMK
- `modules/bedrock_iam/` — Least-privilege IAM role for `llm_service` Bedrock invocations
- `modules/budget/` — AWS Budgets monthly spend alert
- `envs/dev/` — Minimal-cost / AWS Free-Tier profile
- `envs/prod/` — Multi-AZ / Aurora Serverless / KMS CMK production profile

## Why `envs/dev` Avoids EKS, Aurora Serverless, and NAT Gateways
- **ECS on `t3.micro` EC2 instead of EKS:** EKS bills a flat **~$73/mo** control-plane fee with no Free Tier; ECS has **$0** control-plane fee and `t3.micro` + 30 GB EBS are Free-Tier eligible (note: a single public IPv4 address bills ~$3.65/mo unless covered by new-account Free Tier credits).
- **Single-AZ `db.t3.micro` RDS (20 GB) instead of Aurora Serverless v2:** `db.t3.micro` + 20 GB fits AWS RDS Free Tier; Aurora Serverless v2 bills ~$43+/mo at minimum 0.5 ACU.
- **No NAT Gateway in `dev`:** Saves **~$32+/mo**; manage EC2 via AWS SSM Session Manager instead of SSH bastions.
- **SSE-S3 (`AES256`) in `dev` (`create_cmk = false`):** Saves `$1/mo` per KMS CMK; S3 includes 5 GB free tier with 30-day artifact expiry.
- **In-host Redis container in `dev`:** Avoids ~$12+/mo ElastiCache baseline until multi-node scaling is needed.
