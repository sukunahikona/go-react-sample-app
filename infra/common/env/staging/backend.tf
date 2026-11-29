terraform {
  # Bucket name is fixed because backend blocks cannot reference variables.
  # Created by: infra/common/env/staging/bootstrap
  backend "s3" {
    bucket       = "go-react-sample-app-tfstate-staging-217117561102"
    key          = "common/staging/terraform.tfstate"
    region       = "ap-northeast-1"
    encrypt      = true
    use_lockfile = true
  }
}
