provider "aws" {
    access_key = "test"
    secret_key = "test"
    region     = "eu-west-1"
}

resource "aws_s3_bucket" "music-files" {
    bucket = "music-files"
}

endpoints {
    s3      = "http://s3.localhost.localstack.cloud:4566"
}