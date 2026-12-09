variable "name_prefix" {
  type = string
}

variable "subnet_ids" {
  type = list(string)
}

variable "security_group_id" {
  type = string
}

variable "capacity_mode" {
  type        = string
  default     = "ecs_ec2_free_tier"
  description = "ECS has $0 control-plane fee (unlike EKS ~$73/mo). Use 'ecs_ec2_free_tier' in dev or 'ecs_fargate' in prod."

  validation {
    condition     = contains(["ecs_ec2_free_tier", "ecs_fargate"], var.capacity_mode)
    error_message = "capacity_mode must be 'ecs_ec2_free_tier' or 'ecs_fargate'."
  }
}

variable "instance_type" {
  type        = string
  default     = "t3.micro"
  description = "Free-Tier eligible EC2 type (t3.micro or t4g.micro) when using ecs_ec2_free_tier."
}

variable "min_size" {
  type    = number
  default = 1
}

variable "max_size" {
  type    = number
  default = 1
}

variable "desired_capacity" {
  type    = number
  default = 1
}

variable "root_volume_gb" {
  type        = number
  default     = 30
  description = "EBS Free Tier includes up to 30 GB GP2/GP3."
}
