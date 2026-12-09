variable "aws_region" {
  type    = string
  default = "us-east-1"
}

variable "name_prefix" {
  type    = string
  default = "guardline-prod"
}

variable "artifacts_bucket_name" {
  type = string
}

variable "db_master_password" {
  type      = string
  sensitive = true
}

variable "budget_alert_emails" {
  type    = list(string)
  default = []
}
