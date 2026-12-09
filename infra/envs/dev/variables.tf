variable "aws_region" {
  type    = string
  default = "us-east-1"
}

variable "name_prefix" {
  type    = string
  default = "guardline-dev"
}

variable "artifacts_bucket_name" {
  type        = string
  description = "Globally unique S3 bucket name for dev SARIF/log artifacts."
}

variable "db_master_password" {
  type      = string
  sensitive = true
}

variable "ec2_instance_type" {
  type        = string
  default     = "t3.micro"
  description = "Free-Tier eligible instance type (t3.micro or t4g.micro)."
}

variable "rds_instance_class" {
  type        = string
  default     = "db.t3.micro"
  description = "Free-Tier eligible RDS PostgreSQL instance class."
}

variable "budget_alert_emails" {
  type    = list(string)
  default = []
}
