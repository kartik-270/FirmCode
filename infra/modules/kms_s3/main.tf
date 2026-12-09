resource "aws_kms_key" "artifacts" {
  count                   = var.create_cmk ? 1 : 0
  description             = "${var.name_prefix} artifacts and tenant envelope encryption key"
  deletion_window_in_days = 7
  enable_key_rotation     = true
}

resource "aws_kms_alias" "artifacts" {
  count         = var.create_cmk ? 1 : 0
  name          = "alias/${var.name_prefix}-artifacts"
  target_key_id = aws_kms_key.artifacts[0].key_id
}

resource "aws_s3_bucket" "artifacts" {
  bucket        = var.bucket_name
  force_destroy = true
}

resource "aws_s3_bucket_public_access_block" "artifacts" {
  bucket = aws_s3_bucket.artifacts.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

resource "aws_s3_bucket_server_side_encryption_configuration" "artifacts" {
  bucket = aws_s3_bucket.artifacts.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm     = var.create_cmk ? "aws:kms" : "AES256"
      kms_master_key_id = var.create_cmk ? aws_kms_key.artifacts[0].arn : null
    }
  }
}

resource "aws_s3_bucket_lifecycle_configuration" "artifacts" {
  bucket = aws_s3_bucket.artifacts.id

  rule {
    id     = "expire-scan-artifacts"
    status = "Enabled"

    expiration {
      days = var.artifact_retention_days
    }
  }
}
