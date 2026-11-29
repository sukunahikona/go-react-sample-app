project     = "go-react-sample-app"
environment = "staging"
aws_region  = "ap-northeast-1"
azs         = ["ap-northeast-1a", "ap-northeast-1c"]

vpc_cidr             = "10.0.0.0/16"
public_subnet_cidrs  = ["10.0.0.0/24", "10.0.1.0/24"]
private_subnet_cidrs = ["10.0.10.0/24", "10.0.11.0/24"]

db_name            = "go_react_sample_app_staging"
db_master_username = "staging_admin"

# Master password is AWS-managed (manage_master_user_password = true in the
# rds module): generated and stored in Secrets Manager, never passed here.
