variable "name_prefix" {
  type = string
}

variable "bucket_name" {
  type        = string
  description = "Globally unique S3 bucket name for SARIF/logs artifacts."
}

variable "create_cmk" {
  type        = bool
  default     = false
  description = "False uses free AWS-managed SSE-S3 in dev; true creates a KMS CMK ($1/mo) for prod."
}

variable "artifact_retention_days" {
  type        = number
  default     = 30
  description = "Expire old SARIF/raw logs to stay within the 5 GB S3 Free Tier."
}
