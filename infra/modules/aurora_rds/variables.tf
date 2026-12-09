variable "name_prefix" {
  type = string
}

variable "subnet_ids" {
  type = list(string)
}

variable "security_group_id" {
  type = string
}

variable "db_name" {
  type    = string
  default = "guardline"
}

variable "master_username" {
  type    = string
  default = "guardline"
}

variable "master_password" {
  type      = string
  sensitive = true
}

variable "db_mode" {
  type        = string
  default     = "rds_free_tier"
  description = "Use 'rds_free_tier' (db.t3.micro/db.t4g.micro, 20GB) in dev or 'aurora_serverless' in prod."

  validation {
    condition     = contains(["rds_free_tier", "aurora_serverless"], var.db_mode)
    error_message = "db_mode must be 'rds_free_tier' or 'aurora_serverless'."
  }
}

variable "instance_class" {
  type        = string
  default     = "db.t3.micro"
  description = "Free-Tier eligible Single-AZ PostgreSQL instance class."
}

variable "allocated_storage_gb" {
  type        = number
  default     = 20
  description = "Keep at 20 GB in dev to stay within AWS RDS Free Tier."
}

variable "aurora_min_capacity" {
  type    = number
  default = 0.5
}

variable "aurora_max_capacity" {
  type    = number
  default = 4.0
}

variable "skip_final_snapshot" {
  type    = bool
  default = true
}
