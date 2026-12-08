variable "instance_type" {
    description = "The type of the instance"
    type = string
    default = "t3.micro"
}

variable "s3_bucket_name" {
    description = "The name of the S3 bucket"
    type = string
    default = "my-bucket"
}
