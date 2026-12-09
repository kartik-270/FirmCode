output "vpc_id" {
  value = module.network.vpc_id
}

output "ecs_cluster_name" {
  value = module.ecs_eks.cluster_name
}

output "db_endpoint" {
  value = module.aurora_rds.db_endpoint
}

output "artifacts_bucket" {
  value = module.kms_s3.bucket_name
}

output "kms_key_arn" {
  value = module.kms_s3.kms_key_arn
}

output "llm_service_role_arn" {
  value = module.bedrock_iam.llm_service_role_arn
}
