variable "name_prefix" {
  type = string
}

variable "monthly_limit_usd" {
  type    = string
  default = "10"
}

variable "alert_emails" {
  type        = list(string)
  default     = []
  description = "Email addresses notified if AWS spend reaches 80% or 100% of monthly_limit_usd."
}
