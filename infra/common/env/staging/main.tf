module "vpc" {
  source = "../../modules/vpc"

  project              = var.project
  environment          = var.environment
  azs                  = var.azs
  vpc_cidr             = var.vpc_cidr
  public_subnet_cidrs  = var.public_subnet_cidrs
  private_subnet_cidrs = var.private_subnet_cidrs
}

module "rds" {
  source = "../../modules/rds"

  project            = var.project
  environment        = var.environment
  azs                = var.azs
  vpc_id             = module.vpc.vpc_id
  vpc_cidr           = var.vpc_cidr
  private_subnet_ids = module.vpc.private_subnet_ids
  db_name            = var.db_name
  master_username    = var.db_master_username
}

module "bastion" {
  source = "../../modules/bastion"

  project           = var.project
  environment       = var.environment
  vpc_id            = module.vpc.vpc_id
  private_subnet_id = module.vpc.private_subnet_ids[0]
}
