variable "name_prefix" {
  type        = string
  description = "Resource name prefix (e.g. guardline-dev)."
}

variable "vpc_cidr" {
  type    = string
  default = "10.20.0.0/16"
}

variable "azs" {
  type        = list(string)
  description = "Two availability zones (required by RDS subnet groups even in Single-AZ Free Tier)."
}

variable "enable_nat_gateway" {
  type        = bool
  default     = false
  description = "Keep false in Free Tier/dev to avoid ~$32/month NAT Gateway charges."
}

variable "allowed_ssh_cidrs" {
  type        = list(string)
  default     = []
  description = "Leave empty and use AWS SSM Session Manager instead of SSH."
}
