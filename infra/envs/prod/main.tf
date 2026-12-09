data "aws_availability_zones" "available" {
  state = "available"
}

locals {
  azs = slice(data.aws_availability_zones.available.names, 0, 2)
}

module "network" {
  source             = "../../modules/network"
  name_prefix        = var.name_prefix
  azs                = local.azs
  enable_nat_gateway = true
}

module "kms_s3" {
  source                  = "../../modules/kms_s3"
  name_prefix             = var.name_prefix
  bucket_name             = var.artifacts_bucket_name
  create_cmk              = true
  artifact_retention_days = 90
}

module "aurora_rds" {
  source              = "../../modules/aurora_rds"
  name_prefix         = var.name_prefix
  subnet_ids          = module.network.private_subnet_ids
  security_group_id   = module.network.db_security_group_id
  db_mode             = "aurora_serverless"
  master_password     = var.db_master_password
  skip_final_snapshot = false
}

module "ecs_eks" {
  source            = "../../modules/ecs_eks"
  name_prefix       = var.name_prefix
  subnet_ids        = module.network.private_subnet_ids
  security_group_id = module.network.app_security_group_id
  capacity_mode     = "ecs_fargate"
}

module "bedrock_iam" {
  source      = "../../modules/bedrock_iam"
  name_prefix = var.name_prefix
}

module "budget" {
  source            = "../../modules/budget"
  name_prefix       = var.name_prefix
  monthly_limit_usd = "250"
  alert_emails      = var.budget_alert_emails
}
