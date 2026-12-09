resource "aws_db_subnet_group" "this" {
  name       = "${var.name_prefix}-db-subnets"
  subnet_ids = var.subnet_ids

  tags = {
    Name = "${var.name_prefix}-db-subnets"
  }
}

# Free-Tier / Minimal-Cost Dev Mode: Single-AZ RDS PostgreSQL (750 hrs/mo + 20GB gp2/gp3 free tier)
resource "aws_db_instance" "free_tier" {
  count = var.db_mode == "rds_free_tier" ? 1 : 0

  identifier             = "${var.name_prefix}-pg"
  engine                 = "postgres"
  engine_version         = "16"
  instance_class         = var.instance_class
  allocated_storage      = var.allocated_storage_gb
  max_allocated_storage  = var.allocated_storage_gb
  storage_type           = "gp2"
  storage_encrypted      = true
  db_name                = var.db_name
  username               = var.master_username
  password               = var.master_password
  db_subnet_group_name   = aws_db_subnet_group.this.name
  vpc_security_group_ids = [var.security_group_id]
  multi_az               = false
  publicly_accessible    = false
  backup_retention_period = 1
  skip_final_snapshot    = var.skip_final_snapshot
  deletion_protection    = false

  tags = {
    Name = "${var.name_prefix}-pg"
  }
}

# Production Mode: Aurora PostgreSQL Serverless v2 (not Free-Tier eligible)
resource "aws_rds_cluster" "aurora" {
  count = var.db_mode == "aurora_serverless" ? 1 : 0

  cluster_identifier     = "${var.name_prefix}-aurora"
  engine                 = "aurora-postgresql"
  engine_mode            = "provisioned"
  engine_version         = "16.4"
  database_name          = var.db_name
  master_username        = var.master_username
  master_password        = var.master_password
  db_subnet_group_name   = aws_db_subnet_group.this.name
  vpc_security_group_ids = [var.security_group_id]
  storage_encrypted      = true
  skip_final_snapshot    = var.skip_final_snapshot

  serverlessv2_scaling_configuration {
    min_capacity = var.aurora_min_capacity
    max_capacity = var.aurora_max_capacity
  }
}

resource "aws_rds_cluster_instance" "aurora" {
  count = var.db_mode == "aurora_serverless" ? 1 : 0

  identifier         = "${var.name_prefix}-aurora-0"
  cluster_identifier = aws_rds_cluster.aurora[0].id
  instance_class     = "db.serverless"
  engine             = aws_rds_cluster.aurora[0].engine
  engine_version     = aws_rds_cluster.aurora[0].engine_version
}
