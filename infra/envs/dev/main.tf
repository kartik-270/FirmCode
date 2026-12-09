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
  enable_nat_gateway = false
}

module "kms_s3" {
  source                  = "../../modules/kms_s3"
  name_prefix             = var.name_prefix
  bucket_name             = var.artifacts_bucket_name
  create_cmk              = false
  artifact_retention_days = 30
}

module "aurora_rds" {
  source               = "../../modules/aurora_rds"
  name_prefix          = var.name_prefix
  subnet_ids           = module.network.private_subnet_ids
  security_group_id    = module.network.db_security_group_id
  db_mode              = "rds_free_tier"
  instance_class       = var.rds_instance_class
  allocated_storage_gb = 20
  master_password      = var.db_master_password
}

module "ecs_eks" {
  source            = "../../modules/ecs_eks"
  name_prefix       = var.name_prefix
  subnet_ids        = module.network.public_subnet_ids
  security_group_id = module.network.app_security_group_id
  capacity_mode     = "ecs_ec2_free_tier"
  instance_type     = var.ec2_instance_type
  min_size          = 1
  max_size          = 1
  desired_capacity  = 1
  root_volume_gb    = 30
}

module "bedrock_iam" {
  source      = "../../modules/bedrock_iam"
  name_prefix = var.name_prefix
}

module "budget" {
  source            = "../../modules/budget"
  name_prefix       = var.name_prefix
  monthly_limit_usd = "10"
  alert_emails      = var.budget_alert_emails
}
