variable "project" {
  type = string
}

variable "environment" {
  type = string
}

variable "vpc_id" {
  type = string
}

variable "vpc_cidr" {
  type = string
}

variable "private_subnet_ids" {
  type = list(string)
}

variable "azs" {
  type = list(string)
}

variable "db_name" {
  type = string
}

variable "master_username" {
  type = string
}

variable "engine_version" {
  type    = string
  default = "15.19"
}

variable "instance_class" {
  type    = string
  default = "db.t4g.medium"
}
