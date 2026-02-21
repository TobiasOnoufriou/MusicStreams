# provider "aws" {
#   access_key = "test"
#   secret_key = "test"
#   region     = "eu-west-1"
# }

# resource "aws_s3_bucket" "music-files" {
#   bucket = "music-files"

#   endpoints {
#     s3 = "http://s3.localhost.localstack.cloud:4566"
#   }
# }

# resource "aws_vpc" "vpc" {
#   enable_dns_support   = true
#   enable_dns_hostnames = true
#   cidr_block           = "10.0.0.0/16"
# }


# // Ideally we would want this vpc to be only allowed inbound/outbound traffic from, the ec2 instance.
# // Instead of storing on s3 for now just store on local disk. Then come back to this.