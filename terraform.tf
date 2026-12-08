terraform {
    required_version = ">= 1.9.0"
    required_providers {
        aws = {
            source = "hashicorp/aws",
            version = ">= 6.37.0"
        }
        google = {
            source = "hashicorp/google"
            version = ">= 8.12.0"
        }
    }
}
