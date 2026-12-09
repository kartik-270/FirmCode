variable "name_prefix" {
  type = string
}

variable "bedrock_model_arns" {
  type        = list(string)
  default     = ["arn:aws:bedrock:*::foundation-model/*", "arn:aws:bedrock:*:*:inference-profile/*"]
  description = "Tighten to exact .env model ARNs in production."
}
