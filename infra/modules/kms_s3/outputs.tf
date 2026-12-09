output "bucket_name" {
  value = aws_s3_bucket.artifacts.id
}

output "bucket_arn" {
  value = aws_s3_bucket.artifacts.arn
}

output "kms_key_arn" {
  value = var.create_cmk ? aws_kms_key.artifacts[0].arn : null
}
