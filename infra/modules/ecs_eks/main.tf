locals {
  is_arm = startswith(var.instance_type, "t4g") || startswith(var.instance_type, "c7g") || startswith(var.instance_type, "m7g")
  ami_ssm_param = local.is_arm ? (
    "/aws/service/ecs/optimized-ami/amazon-linux-2023/arm64/recommended/image_id"
  ) : (
    "/aws/service/ecs/optimized-ami/amazon-linux-2023/recommended/image_id"
  )
}

data "aws_ssm_parameter" "ecs_ami" {
  count = var.capacity_mode == "ecs_ec2_free_tier" ? 1 : 0
  name  = local.ami_ssm_param
}

# Amazon ECS cluster ($0/mo control plane fee)
resource "aws_ecs_cluster" "this" {
  name = "${var.name_prefix}-cluster"

  setting {
    name  = "containerInsights"
    value = var.capacity_mode == "ecs_fargate" ? "enabled" : "disabled"
  }
}

resource "aws_cloudwatch_log_group" "services" {
  name              = "/guardline/${var.name_prefix}"
  retention_in_days = 7
}

data "aws_iam_policy_document" "ec2_assume" {
  statement {
    actions = ["sts:AssumeRole"]
    principals {
      type        = "Service"
      identifiers = ["ec2.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "ecs_instance" {
  count              = var.capacity_mode == "ecs_ec2_free_tier" ? 1 : 0
  name               = "${var.name_prefix}-ecs-instance-role"
  assume_role_policy = data.aws_iam_policy_document.ec2_assume.json
}

resource "aws_iam_role_policy_attachment" "ecs_instance_core" {
  count      = var.capacity_mode == "ecs_ec2_free_tier" ? 1 : 0
  role       = aws_iam_role.ecs_instance[0].name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AmazonEC2ContainerServiceforEC2Role"
}

resource "aws_iam_role_policy_attachment" "ecs_instance_ssm" {
  count      = var.capacity_mode == "ecs_ec2_free_tier" ? 1 : 0
  role       = aws_iam_role.ecs_instance[0].name
  policy_arn = "arn:aws:iam::aws:policy/AmazonSSMManagedInstanceCore"
}

resource "aws_iam_instance_profile" "ecs_instance" {
  count = var.capacity_mode == "ecs_ec2_free_tier" ? 1 : 0
  name  = "${var.name_prefix}-ecs-instance-profile"
  role  = aws_iam_role.ecs_instance[0].name
}

resource "aws_launch_template" "ecs_ec2" {
  count                  = var.capacity_mode == "ecs_ec2_free_tier" ? 1 : 0
  name_prefix            = "${var.name_prefix}-ecs-"
  image_id               = data.aws_ssm_parameter.ecs_ami[0].value
  instance_type          = var.instance_type
  vpc_security_group_ids = [var.security_group_id]

  iam_instance_profile {
    arn = aws_iam_instance_profile.ecs_instance[0].arn
  }

  block_device_mappings {
    device_name = "/dev/xvda"
    ebs {
      volume_size           = var.root_volume_gb
      volume_type           = "gp3"
      encrypted             = true
      delete_on_termination = true
    }
  }

  metadata_options {
    http_tokens = "required"
  }

  user_data = base64encode(<<-EOF
    #!/bin/bash
    echo "ECS_CLUSTER=${aws_ecs_cluster.this.name}" >> /etc/ecs/ecs.config
  EOF
  )
}

resource "aws_autoscaling_group" "ecs_ec2" {
  count               = var.capacity_mode == "ecs_ec2_free_tier" ? 1 : 0
  name                = "${var.name_prefix}-ecs-asg"
  vpc_zone_identifier = var.subnet_ids
  min_size            = var.min_size
  max_size            = var.max_size
  desired_capacity    = var.desired_capacity

  launch_template {
    id      = aws_launch_template.ecs_ec2[0].id
    version = "$Latest"
  }
}

resource "aws_ecs_capacity_provider" "ec2" {
  count = var.capacity_mode == "ecs_ec2_free_tier" ? 1 : 0
  name  = "${var.name_prefix}-ec2-cp"

  auto_scaling_group_provider {
    auto_scaling_group_arn = aws_autoscaling_group.ecs_ec2[0].arn
    managed_scaling {
      status          = "ENABLED"
      target_capacity = 100
    }
  }
}

resource "aws_ecs_cluster_capacity_providers" "this" {
  cluster_name = aws_ecs_cluster.this.name

  capacity_providers = var.capacity_mode == "ecs_ec2_free_tier" ? [
    aws_ecs_capacity_provider.ec2[0].name
  ] : ["FARGATE", "FARGATE_SPOT"]
}
