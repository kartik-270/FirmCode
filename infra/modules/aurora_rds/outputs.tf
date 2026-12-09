output "db_endpoint" {
  value = var.db_mode == "rds_free_tier" ? aws_db_instance.free_tier[0].endpoint : aws_rds_cluster.aurora[0].endpoint
}
