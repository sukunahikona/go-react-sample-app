output "vpc_id" {
  value = module.vpc.vpc_id
}

output "private_subnet_ids" {
  value = module.vpc.private_subnet_ids
}

output "db_cluster_endpoint" {
  value = module.rds.cluster_endpoint
}

output "db_cluster_reader_endpoint" {
  value = module.rds.cluster_reader_endpoint
}

output "db_master_user_secret_arn" {
  value = module.rds.master_user_secret_arn
}

output "bastion_instance_id" {
  value = module.bastion.instance_id
}
