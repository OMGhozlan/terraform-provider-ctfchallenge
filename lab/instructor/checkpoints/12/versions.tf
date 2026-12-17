terraform {
  required_version = ">= 1.7.0, < 2.0.0"

  required_providers {
    ctfchallenge = {
      source  = "omghozlan/ctfchallenge"
      version = "= 2.0.1"
    }
  }
}

provider "ctfchallenge" {
  region = "core"
}

provider "ctfchallenge" {
  alias  = "edge"
  region = "edge"
}
