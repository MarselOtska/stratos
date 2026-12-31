# Runs STRATOS on the local Docker engine. No cloud account or paid resource is involved.
terraform {
  required_version = ">= 1.5"
  required_providers {
    docker = {
      source  = "kreuzwerker/docker"
      version = "4.7.0"
    }
  }
}

provider "docker" {}

variable "api_key" {
  description = "Inference credential. Also stored in Terraform state."
  type        = string
  sensitive   = true
}

variable "admin_key" {
  description = "Operator credential. Must differ from api_key. Also stored in Terraform state."
  type        = string
  sensitive   = true
}

variable "postgres_password" {
  description = "Ledger password. Letters and digits only, because it is placed in a URL."
  type        = string
  sensitive   = true
  validation {
    condition     = can(regex("^[A-Za-z0-9]{12,}$", var.postgres_password))
    error_message = "Use at least 12 letters and digits."
  }
}

variable "gateway_port" {
  type    = number
  default = 8787
}

variable "dashboard_port" {
  type    = number
  default = 3180
}

locals {
  root = abspath("${path.module}/../..")
}

resource "docker_network" "stratos" {
  name = "stratos-terraform"
}

resource "docker_volume" "ledger" {
  name = "stratos-terraform-ledger"
}

resource "docker_image" "postgres" {
  name         = "postgres:17-alpine"
  keep_locally = true
}

resource "docker_image" "gateway" {
  name = "stratos-gateway:terraform"
  build {
    context = local.root
  }
  triggers = {
    source = sha1(join("", [for f in sort(concat(
      ["Dockerfile", "go.mod", "go.sum"],
      tolist(fileset(local.root, "cmd/**/*.go")),
      tolist(fileset(local.root, "internal/**/*.go")),
      tolist(fileset(local.root, "migrations/*.sql")),
    )) : filesha1("${local.root}/${f}")]))
  }
}

resource "docker_image" "dashboard" {
  name = "stratos-dashboard:terraform"
  build {
    context = "${local.root}/apps/dashboard"
  }
  triggers = {
    source = sha1(join("", [for f in sort(concat(
      ["Dockerfile", "package.json", "package-lock.json"],
      tolist(fileset("${local.root}/apps/dashboard", "app/**")),
    )) : filesha1("${local.root}/apps/dashboard/${f}")]))
  }
}

resource "docker_container" "db" {
  name    = "stratos-terraform-db"
  image   = docker_image.postgres.image_id
  restart = "unless-stopped"
  env     = ["POSTGRES_PASSWORD=${var.postgres_password}"]
  wait    = true
  healthcheck {
    test     = ["CMD", "pg_isready", "-h", "127.0.0.1", "-U", "postgres"]
    interval = "3s"
    timeout  = "3s"
    retries  = 20
  }
  volumes {
    volume_name    = docker_volume.ledger.name
    container_path = "/var/lib/postgresql/data"
  }
  networks_advanced {
    name    = docker_network.stratos.name
    aliases = ["db"]
  }
}

resource "docker_container" "gateway" {
  name    = "stratos-terraform-gateway"
  image   = docker_image.gateway.image_id
  restart = "unless-stopped"
  wait    = true
  env = [
    "DATABASE_URL=postgres://postgres:${var.postgres_password}@db/postgres",
    "API_KEY=${var.api_key}",
    "ADMIN_KEY=${var.admin_key}",
  ]
  ports {
    internal = 8787
    external = var.gateway_port
    ip       = "127.0.0.1"
  }
  networks_advanced {
    name    = docker_network.stratos.name
    aliases = ["gateway"]
  }
  depends_on = [docker_container.db]
}

resource "docker_container" "dashboard" {
  name    = "stratos-terraform-dashboard"
  image   = docker_image.dashboard.image_id
  restart = "unless-stopped"
  env     = ["GATEWAY_URL=http://gateway:8787"]
  ports {
    internal = 3180
    external = var.dashboard_port
    ip       = "127.0.0.1"
  }
  networks_advanced {
    name = docker_network.stratos.name
  }
  depends_on = [docker_container.gateway]
}

output "gateway_url" {
  value = "http://127.0.0.1:${var.gateway_port}"
}

output "dashboard_url" {
  value = "http://127.0.0.1:${var.dashboard_port}"
}
